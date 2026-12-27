package controllers

import (
	"cmp"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/directory"
	"podfish/api/feeds"
	"podfish/api/middleware"
)

const maxDiscoverInput = 200

type discoverResponse struct {
	IsEnabled bool `json:"is_enabled"`
}

// @Tags discover
// @Summary Check whether the server has a key for finding podcasts
// @Router /discover [get]
// @Success 200 {object} controllers.discoverResponse
func (ctl *Controller) GetDiscover(c *gin.Context) {
	c.JSON(http.StatusOK, discoverResponse{IsEnabled: ctl.directory != nil})
}

func (ctl *Controller) requireDirectory(c *gin.Context) {
	if ctl.directory == nil {
		middleware.Abort(c, http.StatusNotFound, "Finding podcasts isn't set up on this server")
	}
}

type discoveredPodcast struct {
	directory.Podcast
	CoverToken string `json:"cover_token"`
}

// @Tags discover
// @Router /discover/search [get]
// @Param q query string true "Words from the title or author"
// @Success 200 {object} []controllers.discoveredPodcast
func (ctl *Controller) GetDiscoverSearch(c *gin.Context) {
	words := strings.TrimSpace(c.Query("q"))
	if words == "" || len(words) > maxDiscoverInput {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Search is invalid")
		return
	}
	podcasts, err := ctl.directory.Search(c.Request.Context(), words)
	ctl.sendDiscovered(c, podcasts, err)
}

// @Tags discover
// @Router /discover/trending [get]
// @Param categories query string false "Names of Podcast Index categories, separated by commas"
// @Param languages query string false "Codes such as en-us, separated by commas"
// @Success 200 {object} []controllers.discoveredPodcast
func (ctl *Controller) GetDiscoverTrending(c *gin.Context) {
	categories, languages := c.Query("categories"), strings.ToLower(c.Query("languages"))
	if len(categories) > maxDiscoverInput || len(languages) > maxDiscoverInput {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Filter is invalid")
		return
	}
	podcasts, err := ctl.directory.Trending(c.Request.Context(), languages, categories)
	ctl.sendDiscovered(c, podcasts, err)
}

func (ctl *Controller) sendDiscovered(c *gin.Context, podcasts []directory.Podcast, err error) {
	if err != nil {
		abortDirectory(c, err)
		return
	}
	res := make([]discoveredPodcast, len(podcasts))
	for i, podcast := range podcasts {
		res[i] = discoveredPodcast{Podcast: podcast, CoverToken: ctl.directory.CoverToken(podcast.ImageURL)}
	}
	c.JSON(http.StatusOK, res)
}

type previewEpisode struct {
	Title       string     `json:"title"`
	PublishedAt *time.Time `json:"published_at"`
	Duration    int        `json:"duration"`
}

type previewResponse struct {
	discoveredPodcast
	Description  string           `json:"description"`
	EpisodeCount int              `json:"episode_count"`
	Episodes     []previewEpisode `json:"episodes"`
}

// @Tags discover
// @Summary Look at a podcast before subscribing, including its latest episodes
// @Router /discover/podcasts/{id} [get]
// @Param id path int true "Podcast Index ID"
// @Success 200 {object} controllers.previewResponse
func (ctl *Controller) GetDiscoverPodcast(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		abortDirectory(c, directory.ErrNotFound)
		return
	}
	podcast, err := ctl.directory.Get(c.Request.Context(), id)
	if err != nil {
		abortDirectory(c, err)
		return
	}
	preview, err := ctl.feeds.Preview(c.Request.Context(), podcast.RSS)
	var feedErr *feeds.Error
	if errors.As(err, &feedErr) {
		middleware.Abort(c, http.StatusUnprocessableEntity, feedErr.Error())
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "preview podcast", err)
		return
	}

	podcast.Title = cmp.Or(preview.Title, podcast.Title)
	podcast.Author = cmp.Or(preview.Author, podcast.Author)
	podcast.ImageURL = cmp.Or(preview.ImageURL, podcast.ImageURL)
	res := previewResponse{
		discoveredPodcast: discoveredPodcast{Podcast: podcast, CoverToken: ctl.directory.CoverToken(podcast.ImageURL)},
		Description:       preview.Description,
		EpisodeCount:      preview.EpisodeCount,
		Episodes:          make([]previewEpisode, len(preview.Latest)),
	}
	for i, episode := range preview.Latest {
		res.Episodes[i] = previewEpisode{Title: episode.Title, Duration: episode.Duration}
		if !episode.PublishedAt.IsZero() {
			res.Episodes[i].PublishedAt = &episode.PublishedAt
		}
	}
	c.JSON(http.StatusOK, res)
}

// @Tags discover
// @Summary Get our copy of a cover from the results
// @Router /discover/covers/{token} [get]
// @Param token path string true "The podcast's cover_token"
// @Param size query string false "Small by default" Enums(large)
// @Produce jpeg
// @Success 200 {file} file
func (ctl *Controller) GetDiscoverCover(c *gin.Context) {
	url, ok := ctl.directory.CoverURL(c.Param("token"))
	if !ok {
		middleware.Abort(c, http.StatusNotFound, "Cover not found")
		return
	}
	ctl.sendCover(c, url)
}

func abortDirectory(c *gin.Context, err error) {
	switch {
	case errors.Is(err, directory.ErrNotFound):
		middleware.Abort(c, http.StatusNotFound, "Podcast not found")
	case errors.Is(err, directory.ErrUnavailable):
		middleware.Abort(c, http.StatusBadGateway, "Podcast Index isn't available right now. You can still add podcasts by RSS link.")
	default:
		middleware.AbortInternal(c, "find podcasts", err)
	}
}
