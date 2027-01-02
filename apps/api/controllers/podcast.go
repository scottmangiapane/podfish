package controllers

import (
	"github.com/gin-gonic/gin"
)

type podcastSettings struct {
	CheckFeed *bool `json:"check_feed" binding:"required"`
}

// @Tags admin
// @Summary Choose whether to check a podcast's feed for new episodes
// @Description This is for everyone. Podcasts without a feed address can't be checked.
// @Router /podcasts/{id} [put]
// @Param id path string true "Podcast ID"
// @Param request body controllers.podcastSettings true "Request body"
// @Success 204
func (ctl *Controller) PutPodcast(c *gin.Context) {
	var req podcastSettings
	if !bind(c, &req) {
		return
	}
	finishChange(c, "change podcast", "Podcast not found", ctl.feeds.SetCheck(c.Param("id"), *req.CheckFeed))
}
