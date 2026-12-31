package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/feeds"
	"podfish/api/middleware"
	"podfish/api/models"
)

const maxImportedFeeds = 2000

// subscribed limits a query to podcasts the user subscribes to. Feed URLs can
// be private, so every podcast or episode query has to go through this.
func subscribed(db *gorm.DB, userID, table string) *gorm.DB {
	return db.Table(table).
		Joins("JOIN subscriptions ON subscriptions.podcast_id = "+table+".podcast_id AND subscriptions.user_id = ?", userID)
}

type subscriptionResponse struct {
	models.Podcast
	EpisodeCount int  `json:"episode_count"`
	HideNew      bool `json:"hide_new"` // from the list of new episodes
}

func (ctl *Controller) subscriptions(c *gin.Context) *gorm.DB {
	return subscribed(ctl.db, middleware.GetUserID(c), "podcasts").Select(`podcasts.*, subscriptions.hide_new,
		(SELECT COUNT(*) FROM episodes WHERE episodes.podcast_id = podcasts.podcast_id) AS episode_count`)
}

// @Tags subscriptions
// @Router /subscriptions [get]
// @Success 200 {object} []controllers.subscriptionResponse
func (ctl *Controller) GetSubscriptions(c *gin.Context) {
	podcasts := []subscriptionResponse{}
	err := ctl.subscriptions(c).
		Order("LOWER(podcasts.title), podcasts.podcast_id").
		Find(&podcasts).Error
	if err != nil {
		middleware.AbortInternal(c, "get subscriptions", err)
		return
	}
	for i := range podcasts {
		podcasts[i].ImageURL = ctl.covers.Address(podcasts[i].ImageURL)
	}
	c.JSON(http.StatusOK, podcasts)
}

// @Tags subscriptions
// @Router /subscriptions/{id} [get]
// @Param id path string true "Podcast ID"
// @Success 200 {object} controllers.subscriptionResponse
func (ctl *Controller) GetSubscription(c *gin.Context) {
	ctl.sendSubscription(c, http.StatusOK, c.Param("id"))
}

func (ctl *Controller) sendSubscription(c *gin.Context, status int, podcastID string) {
	var podcast subscriptionResponse
	err := ctl.subscriptions(c).
		Where("podcasts.podcast_id = ?", podcastID).
		Take(&podcast).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.Abort(c, http.StatusNotFound, "Subscription not found")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "get subscription", err)
		return
	}
	podcast.ImageURL = ctl.covers.Address(podcast.ImageURL)
	c.JSON(status, podcast)
}

type subscriptionRequest struct {
	RSS string `json:"rss" binding:"required"`
}

// @Tags subscriptions
// @Router /subscriptions [post]
// @Param request body controllers.subscriptionRequest true "Request body"
// @Success 201 {object} controllers.subscriptionResponse
func (ctl *Controller) PostSubscription(c *gin.Context) {
	var req subscriptionRequest
	if !bind(c, &req) {
		return
	}
	podcast, err := ctl.feeds.Add(c.Request.Context(), req.RSS)
	if err != nil {
		abortFeed(c, "add podcast", err)
		return
	}
	if _, err := ctl.subscribe(c, podcast.PodcastID); err != nil {
		middleware.AbortInternal(c, "subscribe", err)
		return
	}
	ctl.sendSubscription(c, http.StatusCreated, podcast.PodcastID)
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
		abortFeed(c, "import podcasts", err)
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

type subscriptionSettings struct {
	HideNew *bool `json:"hide_new" binding:"required"`
}

// @Tags subscriptions
// @Router /subscriptions/{id} [put]
// @Param id path string true "Podcast ID"
// @Param request body controllers.subscriptionSettings true "Request body"
// @Success 200 {object} controllers.subscriptionResponse
func (ctl *Controller) PutSubscription(c *gin.Context) {
	var req subscriptionSettings
	if !bind(c, &req) {
		return
	}
	err := ctl.db.Model(&models.Subscription{}).
		Where("user_id = ? AND podcast_id = ?", middleware.GetUserID(c), c.Param("id")).
		Update("hide_new", *req.HideNew).Error
	if err != nil {
		middleware.AbortInternal(c, "update subscription", err)
		return
	}
	ctl.sendSubscription(c, http.StatusOK, c.Param("id"))
}

// @Tags subscriptions
// @Router /subscriptions/{id} [delete]
// @Param id path string true "Podcast ID"
// @Success 204
func (ctl *Controller) DeleteSubscription(c *gin.Context) {
	found, err := ctl.unsubscribe(middleware.GetUserID(c), c.Param("id"))
	if err != nil {
		middleware.AbortInternal(c, "unsubscribe", err)
		return
	}
	if !found {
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

func (ctl *Controller) unsubscribe(userID, podcastID string) (found bool, err error) {
	err = ctl.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Delete(&models.Subscription{}, "user_id = ? AND podcast_id = ?", userID, podcastID)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		found = true
		result = tx.Delete(&models.QueueItem{},
			"user_id = ? AND episode_id IN (SELECT episode_id FROM episodes WHERE podcast_id = ?)", userID, podcastID)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		return bumpQueueVersion(tx, userID)
	})
	return found, err
}

// @Tags subscriptions
// @Summary Subscribe again to a podcast that the user has listened to
// @Router /subscriptions/{id} [post]
// @Param id path string true "Podcast ID"
// @Success 201 {object} controllers.subscriptionResponse
func (ctl *Controller) PostResubscription(c *gin.Context) {
	podcastID := c.Param("id")
	var count int64
	err := listenedTo(ctl.db, middleware.GetUserID(c)).Where("episodes.podcast_id = ?", podcastID).Count(&count).Error
	if err != nil {
		middleware.AbortInternal(c, "resubscribe", err)
		return
	}
	if count == 0 {
		middleware.Abort(c, http.StatusNotFound, "Podcast not found")
		return
	}
	if _, err := ctl.subscribe(c, podcastID); err != nil {
		middleware.AbortInternal(c, "resubscribe", err)
		return
	}
	ctl.sendSubscription(c, http.StatusCreated, podcastID)
}
