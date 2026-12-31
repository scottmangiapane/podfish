package controllers

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/middleware"
	"podfish/api/models"
)

const maxQueueLength = 1000

// Changes are sent instead of whole queues, so that edits made on two devices
// at once are combined. Repeating one has no effect, so retrying is safe.
const (
	queueAppend = "append"
	queueInsert = "insert"
	queueRemove = "remove"
)

type queueChange struct {
	Action    string `json:"action" binding:"oneof=append insert remove"`
	EpisodeID string `json:"episode_id" binding:"required"`
	AfterID   string `json:"after_id"` // for insert, or empty to go first
}

type queueSyncRequest struct {
	Version int64         `json:"version" binding:"min=0"` // from the last sync, or 0
	Changes []queueChange `json:"changes" binding:"max=200,dive"`
}

type queueSyncResponse struct {
	Version  int64           `json:"version"`
	Episodes []listedEpisode `json:"episodes"` // null if nothing changed since the given version
}

// @Tags queue
// @Summary Send and receive changes to the queue
// @Router /queue/sync [post]
// @Param request body controllers.queueSyncRequest true "Request body"
// @Success 200 {object} controllers.queueSyncResponse
func (ctl *Controller) PostQueueSync(c *gin.Context) {
	var req queueSyncRequest
	if !bind(c, &req) {
		return
	}
	userID := middleware.GetUserID(c)
	var res queueSyncResponse
	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		if err := changeQueue(tx, userID, req.Changes); err != nil {
			return err
		}
		err := tx.Table("users").Select("queue_version").Where("user_id = ?", userID).Scan(&res.Version).Error
		if err != nil || (len(req.Changes) == 0 && req.Version == res.Version) {
			return err
		}
		res.Episodes = []listedEpisode{}
		return listEpisodes(tx, userID).
			Joins("JOIN queue_items ON queue_items.episode_id = episodes.episode_id AND queue_items.user_id = ?", userID).
			Order("queue_items.position").
			Find(&res.Episodes).Error
	})
	if err != nil {
		middleware.AbortInternal(c, "sync queue", err)
		return
	}
	ctl.setCovers(res.Episodes)
	c.JSON(http.StatusOK, res)
}

func changeQueue(tx *gorm.DB, userID string, changes []queueChange) error {
	if len(changes) == 0 {
		return nil
	}
	var before []string
	err := tx.Model(&models.QueueItem{}).
		Where("user_id = ?", userID).
		Order("position").
		Pluck("episode_id", &before).Error
	if err != nil {
		return err
	}

	ids := make([]string, len(changes))
	for i, change := range changes {
		ids[i] = change.EpisodeID
	}
	var allowed []string
	err = subscribed(tx, userID, "episodes").
		Where("episodes.episode_id IN ?", ids).
		Pluck("episodes.episode_id", &allowed).Error
	if err != nil {
		return err
	}

	queue := slices.Clone(before)
	for _, change := range changes {
		if change.Action == queueRemove || slices.Contains(allowed, change.EpisodeID) {
			queue = applyChange(queue, change)
		}
	}
	if slices.Equal(before, queue) {
		return nil
	}

	if err := tx.Delete(&models.QueueItem{}, "user_id = ?", userID).Error; err != nil {
		return err
	}
	items := make([]models.QueueItem, len(queue))
	for i, id := range queue {
		items[i] = models.QueueItem{UserID: userID, EpisodeID: id, Position: i}
	}
	if len(items) > 0 {
		if err := tx.CreateInBatches(items, 200).Error; err != nil {
			return err
		}
	}
	return bumpQueueVersion(tx, userID)
}

func applyChange(queue []string, change queueChange) []string {
	index := slices.Index(queue, change.EpisodeID)
	if change.Action == queueAppend && index >= 0 {
		return queue
	}
	if index >= 0 {
		queue = slices.Delete(queue, index, index+1)
	}
	if change.Action == queueRemove || len(queue) >= maxQueueLength {
		return queue
	}
	if change.Action == queueAppend {
		return append(queue, change.EpisodeID)
	}
	// Goes first if the other episode is gone, since that one has most likely been played.
	return slices.Insert(queue, slices.Index(queue, change.AfterID)+1, change.EpisodeID)
}

func bumpQueueVersion(tx *gorm.DB, userID string) error {
	return tx.Table("users").
		Where("user_id = ?", userID).
		Update("queue_version", gorm.Expr("queue_version + 1")).Error
}
