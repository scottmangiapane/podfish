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
	ctl.serveCover(c, ctl.db.Table("podcasts").
		Select("podcasts.image_url").
		Joins("JOIN subscriptions ON subscriptions.podcast_id = podcasts.podcast_id").
		Where("podcasts.podcast_id = ?", c.Param("id")))
}

// @Tags episodes
// @Summary Get our copy of an episode's cover, or its podcast's if it doesn't have one
// @Router /episodes/{id}/cover [get]
// @Param id path string true "Episode ID"
// @Param size query string false "Small by default" Enums(large)
// @Produce jpeg
// @Success 200 {file} file
func (ctl *Controller) GetEpisodeCover(c *gin.Context) {
	ctl.serveCover(c, ctl.db.Table("episodes").
		Select("COALESCE(NULLIF(episodes.image_url, ''), podcasts.image_url)").
		Joins("JOIN podcasts ON podcasts.podcast_id = episodes.podcast_id").
		Joins("JOIN subscriptions ON subscriptions.podcast_id = podcasts.podcast_id").
		Where("episodes.episode_id = ?", c.Param("id")))
}

// serveCover takes a query for the URL of the original. It never redirects
// there, because apps would send their session token along.
func (ctl *Controller) serveCover(c *gin.Context, query *gorm.DB) {
	var urls []string
	err := query.Where("subscriptions.user_id = ?", middleware.GetUserID(c)).Limit(1).Scan(&urls).Error
	if err != nil {
		middleware.AbortInternal(c, "get cover", err)
		return
	}
	if len(urls) == 0 || urls[0] == "" {
		middleware.Abort(c, http.StatusNotFound, "Cover not found")
		return
	}
	ctl.sendCover(c, urls[0])
}

func (ctl *Controller) sendCover(c *gin.Context, url string) {
	size := covers.Small
	if c.Query("size") == "large" {
		size = covers.Large
	}
	path, err := ctl.covers.Get(c.Request.Context(), url, size)
	if errors.Is(err, covers.ErrUnavailable) {
		middleware.Abort(c, http.StatusBadGateway, "Cover is unavailable")
		return
	}
	if err != nil {
		if c.Request.Context().Err() == nil {
			middleware.AbortInternal(c, "get cover", err)
		}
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
