package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podcastapp/api/database"
	"podcastapp/api/feeds"
	"podcastapp/api/middleware"
	"podcastapp/api/models"
)

const maxImportedFeeds = 2000

// subscribed limits a query to podcasts the user subscribes to. Feed URLs can
// be private, so every podcast or episode query has to go through this.
func (ctl *Controller) subscribed(c *gin.Context, table string) *gorm.DB {
	return ctl.db.Table(table).
		Joins("JOIN subscriptions ON subscriptions.podcast_id = "+table+".podcast_id AND subscriptions.user_id = ?",
			middleware.GetUserID(c))
}

// @Tags subscriptions
// @Router /subscriptions [get]
// @Success 200 {object} []models.Podcast
func (ctl *Controller) GetSubscriptions(c *gin.Context) {
	podcasts := []models.Podcast{}
	err := ctl.subscribed(c, "podcasts").
		Select("podcasts.*").
		Order("LOWER(podcasts.title), podcasts.podcast_id").
		Find(&podcasts).Error
	if err != nil {
		middleware.AbortInternal(c, "get subscriptions", err)
		return
	}
	c.JSON(http.StatusOK, podcasts)
}

// @Tags subscriptions
// @Router /subscriptions/{id} [get]
// @Param id path string true "Podcast ID"
// @Success 200 {object} models.Podcast
func (ctl *Controller) GetSubscription(c *gin.Context) {
	var podcast models.Podcast
	err := ctl.subscribed(c, "podcasts").
		Select("podcasts.*").
		Where("podcasts.podcast_id = ?", c.Param("id")).
		Take(&podcast).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.Abort(c, http.StatusNotFound, "Subscription not found")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "get subscription", err)
		return
	}
	c.JSON(http.StatusOK, podcast)
}

type subscriptionRequest struct {
	RSS string `json:"rss" binding:"required"`
}

// @Tags subscriptions
// @Router /subscriptions [post]
// @Param request body controllers.subscriptionRequest true "Request body"
// @Success 201 {object} models.Podcast
func (ctl *Controller) PostSubscription(c *gin.Context) {
	var req subscriptionRequest
	if !bind(c, &req) {
		return
	}
	podcast, err := ctl.feeds.Add(c.Request.Context(), req.RSS)
	var feedErr *feeds.Error
	if errors.As(err, &feedErr) {
		middleware.Abort(c, http.StatusUnprocessableEntity, feedErr.Error())
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "add podcast", err)
		return
	}
	if _, err := ctl.subscribe(c, podcast.PodcastID); err != nil {
		middleware.AbortInternal(c, "subscribe", err)
		return
	}
	c.JSON(http.StatusCreated, podcast)
}

type importResponse struct {
	Added             int `json:"added"`
	AlreadySubscribed int `json:"already_subscribed"`
	Invalid           int `json:"invalid"`
}

// @Tags subscriptions
// @Summary Import an OPML file
// @Description Episodes show up over the next few minutes as each feed is fetched.
// @Router /subscriptions/import [post]
// @Accept xml
// @Param request body string true "OPML file"
// @Success 200 {object} controllers.importResponse
func (ctl *Controller) PostSubscriptionsImport(c *gin.Context) {
	imported, err := feeds.ParseOPML(c.Request.Body)
	if err != nil {
		middleware.Abort(c, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(imported) > maxImportedFeeds {
		middleware.Abort(c, http.StatusUnprocessableEntity, "That file has too many podcasts")
		return
	}

	var res importResponse
	for _, feed := range imported {
		podcast, err := ctl.feeds.AddLater(feed.RSS, feed.Title)
		var feedErr *feeds.Error
		if errors.As(err, &feedErr) {
			res.Invalid++
			continue
		}
		if err != nil {
			middleware.AbortInternal(c, "import podcasts", err)
			return
		}
		added, err := ctl.subscribe(c, podcast.PodcastID)
		if err != nil {
			middleware.AbortInternal(c, "import podcasts", err)
			return
		}
		if added {
			res.Added++
		} else {
			res.AlreadySubscribed++
		}
	}
	c.JSON(http.StatusOK, res)
}

// @Tags subscriptions
// @Router /subscriptions/{id} [delete]
// @Param id path string true "Podcast ID"
// @Success 204
func (ctl *Controller) DeleteSubscription(c *gin.Context) {
	result := ctl.db.Delete(&models.Subscription{},
		"user_id = ? AND podcast_id = ?", middleware.GetUserID(c), c.Param("id"))
	if result.Error != nil {
		middleware.AbortInternal(c, "unsubscribe", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		middleware.Abort(c, http.StatusNotFound, "Subscription not found")
		return
	}
	c.Status(http.StatusNoContent)
}

func (ctl *Controller) subscribe(c *gin.Context, podcastID string) (added bool, err error) {
	result := ctl.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.Subscription{
		UserID:    middleware.GetUserID(c),
		PodcastID: podcastID,
		CreatedAt: database.Now(),
	})
	return result.RowsAffected == 1, result.Error
}
