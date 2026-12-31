package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/middleware"
)

const maxHistory = 100

// listenedTo has the episodes that the user has listened to, including those of
// podcasts they've unsubscribed from since.
func listenedTo(db *gorm.DB, userID string) *gorm.DB {
	return db.Table("episodes").
		Joins("JOIN progress ON progress.episode_id = episodes.episode_id AND progress.user_id = ?", userID).
		Where("progress.listened_at IS NOT NULL")
}

// @Tags episodes
// @Summary Episodes that the user has listened to, latest first
// @Description This includes podcasts they've unsubscribed from, but without what's needed to play them.
// @Router /episodes/history [get]
// @Success 200 {object} []controllers.listedEpisode
func (ctl *Controller) GetHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	episodes := []listedEpisode{}
	err := selectListed(listenedTo(ctl.db, userID)).
		Select(listedColumns+", progress.listened_at, subscriptions.user_id IS NULL AS not_subscribed").
		Joins("LEFT JOIN subscriptions ON subscriptions.podcast_id = episodes.podcast_id AND subscriptions.user_id = ?", userID).
		Order("progress.listened_at DESC, episodes.episode_id").
		Limit(maxHistory).
		Find(&episodes).Error
	if err != nil {
		middleware.AbortInternal(c, "get history", err)
		return
	}
	for i := range episodes {
		if episodes[i].NotSubscribed {
			episodes[i].AudioURL = ""
			episodes[i].SaveState = ""
		}
	}
	ctl.setCovers(episodes)
	c.JSON(http.StatusOK, episodes)
}
