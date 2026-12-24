package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podcastapp/api/middleware"
	"podcastapp/api/models"
)

type episodesQuery struct {
	Cursor    string `form:"cursor"`
	Limit     int    `form:"limit,default=50" binding:"min=1,max=200"`
	PodcastID string `form:"podcast_id"`
	Sort      string `form:"sort,default=desc" binding:"oneof=asc desc"`
}

// @Tags episodes
// @Router /episodes [get]
// @Param cursor query string false "ID of the last episode on the previous page"
// @Param limit query int false "Limit" default(50)
// @Param podcast_id query string false "Podcast ID"
// @Param sort query string false "Sort by date" Enums(asc, desc) default(desc)
// @Success 200 {object} []models.Episode
func (ctl *Controller) GetEpisodes(c *gin.Context) {
	var req episodesQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Request is invalid")
		return
	}

	query := ctl.subscribed(c, "episodes").Select("episodes.*")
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

	episodes := []models.Episode{}
	if err := query.Order(order).Limit(req.Limit).Find(&episodes).Error; err != nil {
		middleware.AbortInternal(c, "get episodes", err)
		return
	}
	c.JSON(http.StatusOK, episodes)
}

// @Tags episodes
// @Router /episodes/{id} [get]
// @Param id path string true "Episode ID"
// @Success 200 {object} models.Episode
func (ctl *Controller) GetEpisode(c *gin.Context) {
	if episode, ok := ctl.findEpisode(c, c.Param("id")); ok {
		c.JSON(http.StatusOK, episode)
	}
}

func (ctl *Controller) findEpisode(c *gin.Context, id string) (*models.Episode, bool) {
	var episode models.Episode
	err := ctl.subscribed(c, "episodes").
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
