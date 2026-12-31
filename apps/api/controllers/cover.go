package controllers

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/covers"
	"podfish/api/middleware"
)

// @Tags subscriptions
// @Summary Get our copy of a podcast's cover
// @Router /subscriptions/{id}/cover [get]
// @Param id path string true "Podcast ID"
// @Param size query string false "Small by default" Enums(large)
// @Produce jpeg
// @Success 200 {file} file
func (ctl *Controller) GetSubscriptionCover(c *gin.Context) {
	query := ctl.db.Table("podcasts").
		Select("podcasts.image_url").
		Joins("JOIN subscriptions ON subscriptions.podcast_id = podcasts.podcast_id").
		Where("podcasts.podcast_id = ? AND subscriptions.user_id = ?", c.Param("id"), middleware.GetUserID(c))
	if url, ok := ctl.findCover(c, query); ok {
		ctl.sendCover(c, url)
	}
}

// @Tags episodes
// @Summary Get our copy of an episode's cover, or its podcast's if it doesn't have one
// @Router /episodes/{id}/cover [get]
// @Param id path string true "Episode ID"
// @Param size query string false "Small by default" Enums(large)
// @Produce jpeg
// @Success 200 {file} file
func (ctl *Controller) GetEpisodeCover(c *gin.Context) {
	if url, ok := ctl.findCover(c, ctl.episodeCover(c)); ok {
		ctl.sendCover(c, url)
	}
}

type coverColor struct {
	Color string `json:"color" example:"#1a2b3c"` // Empty if it's close to black and white
}

// @Tags episodes
// @Summary Get the main color of an episode's cover, or of its podcast's if it doesn't have one
// @Router /episodes/{id}/cover/color [get]
// @Param id path string true "Episode ID"
// @Success 200 {object} controllers.coverColor
func (ctl *Controller) GetEpisodeCoverColor(c *gin.Context) {
	url, ok := ctl.findCover(c, ctl.episodeCover(c))
	if !ok {
		return
	}
	color, err := ctl.covers.Color(c.Request.Context(), url)
	if err != nil {
		abortCover(c, err)
		return
	}
	c.JSON(http.StatusOK, coverColor{Color: color})
}

// episodeCover also finds episodes in the user's history that they can't open
// anymore.
func (ctl *Controller) episodeCover(c *gin.Context) *gorm.DB {
	userID := middleware.GetUserID(c)
	return ctl.db.Table("episodes").
		Select("COALESCE(NULLIF(episodes.image_url, ''), podcasts.image_url)").
		Joins("JOIN podcasts ON podcasts.podcast_id = episodes.podcast_id").
		Joins("LEFT JOIN subscriptions ON subscriptions.podcast_id = episodes.podcast_id AND subscriptions.user_id = ?", userID).
		Joins("LEFT JOIN progress ON progress.episode_id = episodes.episode_id AND progress.user_id = ?", userID).
		Where("episodes.episode_id = ?", c.Param("id")).
		Where("(subscriptions.user_id IS NOT NULL OR progress.listened_at IS NOT NULL)")
}

// findCover returns the URL of the original. If there isn't one that the user can
// see, it responds with an error.
func (ctl *Controller) findCover(c *gin.Context, query *gorm.DB) (string, bool) {
	var urls []string
	err := query.Limit(1).Scan(&urls).Error
	if err != nil {
		middleware.AbortInternal(c, "get cover", err)
		return "", false
	}
	if len(urls) == 0 || urls[0] == "" {
		middleware.Abort(c, http.StatusNotFound, "Cover not found")
		return "", false
	}
	return urls[0], true
}

// sendCover never redirects to the original, because apps would send their
// session token along.
func (ctl *Controller) sendCover(c *gin.Context, url string) {
	size := covers.Small
	if c.Query("size") == "large" {
		size = covers.Large
	}
	path, err := ctl.covers.Get(c.Request.Context(), url, size)
	if err != nil {
		abortCover(c, err)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		middleware.AbortInternal(c, "get cover", err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "private, max-age=86400")
	c.Header("Content-Type", "image/jpeg")
	c.Header("ETag", `"`+filepath.Base(path)+`"`)
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, file)
}

func abortCover(c *gin.Context, err error) {
	switch {
	case errors.Is(err, covers.ErrUnavailable):
		middleware.Abort(c, http.StatusBadGateway, "Cover is unavailable")
	case c.Request.Context().Err() == nil:
		middleware.AbortInternal(c, "get cover", err)
	}
}
