package controllers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/middleware"
	"podfish/api/models"
)

const (
	maxListedEpisodes = 500
	maxNextEpisodes   = 10
	newEpisodeAge     = 14 * 24 * time.Hour
)

// listedEpisode has what's needed to show and play an episode. Descriptions are
// left out because they can be very long.
type listedEpisode struct {
	EpisodeID       string    `json:"episode_id"`
	PodcastID       string    `json:"podcast_id"`
	PodcastTitle    string    `json:"podcast_title"`
	PodcastImageURL string    `json:"podcast_image_url"`
	Title           string    `json:"title"`
	PublishedAt     time.Time `json:"published_at"`
	Duration        int       `json:"duration"`
	AudioURL        string    `json:"audio_url"`
	ImageURL        string    `json:"image_url"`
	SaveState       string    `json:"save_state" enums:",waiting,saved,failed"` // on the server

	// These are only in the history.
	ListenedAt    *time.Time `json:"listened_at,omitempty"`
	NotSubscribed bool       `json:"not_subscribed,omitempty"`

	// This is only in the details.
	IsLastCopy bool `json:"is_last_copy,omitempty"` // It's saved, but may not be available anywhere else.
}

type episodeDetails struct {
	listedEpisode
	Description string `json:"description"` // sanitized HTML
	InFeed      bool   `json:"in_feed"`
}

const listedColumns = `episodes.*, podcasts.title AS podcast_title, podcasts.image_url AS podcast_image_url, CASE
	WHEN saved_episodes.path <> '' THEN 'saved'
	WHEN saved_episodes.next_attempt_at IS NOT NULL THEN 'waiting'
	WHEN saved_episodes.error <> '' THEN 'failed'
	ELSE '' END AS save_state`

func listEpisodes(db *gorm.DB, userID string) *gorm.DB {
	return selectListed(subscribed(db, userID, "episodes"))
}

// selectListed fills in a listedEpisode for each episode of a query.
func selectListed(episodes *gorm.DB) *gorm.DB {
	return episodes.
		Select(listedColumns).
		Joins("JOIN podcasts ON podcasts.podcast_id = episodes.podcast_id").
		Joins("LEFT JOIN saved_episodes ON saved_episodes.episode_id = episodes.episode_id")
}

// setCovers lets apps know about covers that have changed without getting a new URL.
func (ctl *Controller) setCovers(episodes []listedEpisode) {
	for i := range episodes {
		ctl.setCover(&episodes[i])
	}
}

func (ctl *Controller) setCover(episode *listedEpisode) {
	episode.ImageURL = ctl.covers.Address(episode.ImageURL)
	episode.PodcastImageURL = ctl.covers.Address(episode.PodcastImageURL)
}

type episodesQuery struct {
	Cursor    string `form:"cursor"`
	Limit     int    `form:"limit,default=50" binding:"min=1,max=200"`
	PodcastID string `form:"podcast_id"`
	Search    string `form:"search" binding:"max=200"`
	Sort      string `form:"sort,default=desc" binding:"oneof=asc desc"`
}

// @Tags episodes
// @Router /episodes [get]
// @Param cursor query string false "ID of the last episode on the previous page"
// @Param limit query int false "Limit" default(50)
// @Param podcast_id query string false "Podcast ID"
// @Param search query string false "Words in the title, in any order"
// @Param sort query string false "Sort by date" Enums(asc, desc) default(desc)
// @Success 200 {object} []controllers.listedEpisode
func (ctl *Controller) GetEpisodes(c *gin.Context) {
	var req episodesQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Request is invalid")
		return
	}

	query := listEpisodes(ctl.db, middleware.GetUserID(c))
	if req.PodcastID != "" {
		query = query.Where("episodes.podcast_id = ?", req.PodcastID)
	}
	comparison, order := "<", "episodes.published_at DESC, episodes.episode_id DESC"
	if req.Sort == "asc" {
		comparison, order = ">", "episodes.published_at, episodes.episode_id"
	}
	if req.Cursor != "" {
		last, ok := ctl.findEpisode(c, req.Cursor)
		if !ok {
			return
		}
		query = query.Where("(episodes.published_at, episodes.episode_id) "+comparison+" (?, ?)",
			last.PublishedAt, last.EpisodeID)
	}

	query = query.Order(order).Session(&gorm.Session{}) // Lets it run more than once.
	if words := strings.Fields(simplify(req.Search)); len(words) > 0 {
		ids, err := findTitles(query, words, req.Limit)
		if err != nil {
			middleware.AbortInternal(c, "search episodes", err)
			return
		}
		query = query.Where("episodes.episode_id IN ?", ids)
	}

	episodes := []listedEpisode{}
	if err := query.Limit(req.Limit).Find(&episodes).Error; err != nil {
		middleware.AbortInternal(c, "get episodes", err)
		return
	}
	ctl.setCovers(episodes)
	c.JSON(http.StatusOK, episodes)
}

// @Tags episodes
// @Summary Recent episodes that the user hasn't started
// @Router /episodes/new [get]
// @Success 200 {object} []controllers.listedEpisode
func (ctl *Controller) GetNewEpisodes(c *gin.Context) {
	userID := middleware.GetUserID(c)
	episodes := []listedEpisode{}
	err := listEpisodes(ctl.db, userID).
		Joins("LEFT JOIN progress ON progress.episode_id = episodes.episode_id AND progress.user_id = ?", userID).
		Where("NOT subscriptions.hide_new").
		Where("episodes.published_at > ?", database.Now().Add(-newEpisodeAge)).
		Where("progress.episode_id IS NULL OR (progress.position = 0 AND NOT progress.played)").
		Order("episodes.published_at DESC, episodes.episode_id DESC").
		Limit(maxListedEpisodes).
		Find(&episodes).Error
	if err != nil {
		middleware.AbortInternal(c, "get new episodes", err)
		return
	}
	ctl.setCovers(episodes)
	c.JSON(http.StatusOK, episodes)
}

// @Tags episodes
// @Summary Episodes that the user has started but not finished, latest first
// @Router /episodes/in-progress [get]
// @Success 200 {object} []controllers.listedEpisode
func (ctl *Controller) GetInProgressEpisodes(c *gin.Context) {
	userID := middleware.GetUserID(c)
	episodes := []listedEpisode{}
	err := listEpisodes(ctl.db, userID).
		Joins("JOIN progress ON progress.episode_id = episodes.episode_id AND progress.user_id = ?", userID).
		Where("progress.position > 0 AND NOT progress.played").
		Order("progress.updated_at DESC, episodes.episode_id").
		Limit(maxListedEpisodes).
		Find(&episodes).Error
	if err != nil {
		middleware.AbortInternal(c, "get episodes in progress", err)
		return
	}
	ctl.setCovers(episodes)
	c.JSON(http.StatusOK, episodes)
}

// @Tags episodes
// @Router /episodes/{id} [get]
// @Param id path string true "Episode ID"
// @Success 200 {object} controllers.episodeDetails
func (ctl *Controller) GetEpisode(c *gin.Context) {
	episode, ok := ctl.findEpisode(c, c.Param("id"))
	if !ok {
		return
	}
	details := episodeDetails{Description: episode.Description, InFeed: episode.InFeed}
	err := listEpisodes(ctl.db, middleware.GetUserID(c)).
		Select(listedColumns+`, COALESCE(saved_episodes.path <> '', FALSE)
			AND NOT (episodes.in_feed AND podcasts.check_feed) AS is_last_copy`).
		Where("episodes.episode_id = ?", episode.EpisodeID).
		Take(&details.listedEpisode).Error
	if err != nil {
		middleware.AbortInternal(c, "get episode", err)
		return
	}
	ctl.setCover(&details.listedEpisode)
	c.JSON(http.StatusOK, details)
}

// @Tags episodes
// @Summary What to play after an episode
// @Description Unfinished episodes of the same podcast. Newer ones come first, starting with the oldest of them.
// @Description After those are older ones, starting with the most recent.
// @Router /episodes/{id}/next [get]
// @Param id path string true "Episode ID"
// @Success 200 {object} []controllers.listedEpisode
func (ctl *Controller) GetNextEpisodes(c *gin.Context) {
	episode, ok := ctl.findEpisode(c, c.Param("id"))
	if !ok {
		return
	}
	userID := middleware.GetUserID(c)
	episodes := []listedEpisode{}
	err := ctl.db.
		Table("(?) AS listed", listEpisodes(ctl.db, userID).
			Select(listedColumns+", (episodes.published_at, episodes.episode_id) > (?, ?) AS is_newer", episode.PublishedAt, episode.EpisodeID).
			Joins("LEFT JOIN progress ON progress.episode_id = episodes.episode_id AND progress.user_id = ?", userID).
			Where("episodes.podcast_id = ? AND episodes.episode_id <> ?", episode.PodcastID, episode.EpisodeID).
			Where("progress.episode_id IS NULL OR NOT progress.played").
			Where("episodes.in_feed OR saved_episodes.path <> ''")). // Others may not play anymore.
		Order(`is_newer DESC,
			CASE WHEN is_newer THEN published_at END, CASE WHEN is_newer THEN episode_id END,
			published_at DESC, episode_id DESC`).
		Limit(maxNextEpisodes).
		Find(&episodes).Error
	if err != nil {
		middleware.AbortInternal(c, "get next episodes", err)
		return
	}
	ctl.setCovers(episodes)
	c.JSON(http.StatusOK, episodes)
}

func (ctl *Controller) findEpisode(c *gin.Context, id string) (*models.Episode, bool) {
	var episode models.Episode
	err := subscribed(ctl.db, middleware.GetUserID(c), "episodes").
		Select("episodes.*").
		Where("episodes.episode_id = ?", id).
		Take(&episode).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.Abort(c, http.StatusNotFound, "Episode not found")
		return nil, false
	}
	if err != nil {
		middleware.AbortInternal(c, "get episode", err)
		return nil, false
	}
	return &episode, true
}
