package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/middleware"
	"podfish/api/models"
)

type progressChange struct {
	EpisodeID string `json:"episode_id" binding:"required"`
	Position  int    `json:"position" binding:"min=0,max=10000000"` // in seconds
	Played    bool   `json:"played"`
	Duration  int    `json:"duration" binding:"min=0,max=10000000"` // in seconds, or 0 to keep the last one
	// How long ago this happened. Unlike a date, it's right even if the device's clock isn't.
	AgeMS int64 `json:"age_ms" binding:"min=0,max=315360000000"`
	// How long ago the user really listened, if they have since the last sync.
	ListenedAgeMS *int64 `json:"listened_age_ms" binding:"omitempty,min=0,max=315360000000"`
}

type progressSyncRequest struct {
	Since   int64            `json:"since" binding:"min=0"` // version from the last sync, or 0
	Changes []progressChange `json:"changes" binding:"max=200,dive"`
}

type progressSyncResponse struct {
	Version int64             `json:"version"`
	Changes []models.Progress `json:"changes"`
}

// @Tags progress
// @Summary Send and receive playback progress
// @Description The latest listening wins. Returns everything that changed since the given version, plus the
// @Description current progress for any changes that lost.
// @Router /progress/sync [post]
// @Param request body controllers.progressSyncRequest true "Request body"
// @Success 200 {object} controllers.progressSyncResponse
func (ctl *Controller) PostProgressSync(c *gin.Context) {
	var req progressSyncRequest
	if !bind(c, &req) {
		return
	}
	userID := middleware.GetUserID(c)
	res := progressSyncResponse{Changes: []models.Progress{}}
	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		version, rejected, err := saveProgress(tx, userID, req.Changes)
		if err != nil {
			return err
		}
		res.Version = version
		since := req.Since
		if since > version { // The server was restored from a backup.
			since = 0
		}
		return tx.
			Where("user_id = ? AND (version > ? OR episode_id IN ?)", userID, since, rejected).
			Order("version, episode_id").
			Find(&res.Changes).Error
	})
	if err != nil {
		middleware.AbortInternal(c, "sync progress", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// saveProgress returns the user's current version and the episodes whose saved
// progress was newer. Episodes that no longer exist are skipped.
func saveProgress(tx *gorm.DB, userID string, changes []progressChange) (version int64, rejected []string, err error) {
	err = tx.Table("users").Select("progress_version").Where("user_id = ?", userID).Scan(&version).Error
	if err != nil || len(changes) == 0 {
		return version, nil, err
	}
	version++
	if err := tx.Table("users").Where("user_id = ?", userID).Update("progress_version", version).Error; err != nil {
		return 0, nil, err
	}

	now := database.Now()
	for _, change := range changes {
		result := tx.Exec(`
			INSERT INTO progress (user_id, episode_id, position, played, duration, updated_at, version)
			SELECT ?, episode_id, ?, ?, ?, ?, ? FROM episodes WHERE episode_id = ?
			ON CONFLICT (user_id, episode_id) DO UPDATE SET
				position = excluded.position,
				played = excluded.played,
				duration = CASE WHEN excluded.duration > 0 THEN excluded.duration ELSE progress.duration END,
				updated_at = excluded.updated_at,
				version = excluded.version
			WHERE excluded.updated_at >= progress.updated_at`,
			userID, change.Position, change.Played, change.Duration,
			now.Add(-time.Duration(change.AgeMS)*time.Millisecond), version, change.EpisodeID)
		if result.Error != nil {
			return 0, nil, result.Error
		}
		if result.RowsAffected == 0 {
			rejected = append(rejected, change.EpisodeID)
		}
		if change.ListenedAgeMS != nil {
			listenedAt := now.Add(-time.Duration(*change.ListenedAgeMS) * time.Millisecond)
			if err := saveListening(tx, userID, change.EpisodeID, listenedAt); err != nil {
				return 0, nil, err
			}
		}
	}
	return version, rejected, nil
}

// saveListening adds an episode to the user's history, even if its progress was
// too old to use. They have to be subscribed, or anyone who knows an episode's ID
// could find out about a private podcast.
func saveListening(tx *gorm.DB, userID, episodeID string, listenedAt time.Time) error {
	return tx.Exec(`
		UPDATE progress SET listened_at = ?
		WHERE user_id = ? AND episode_id = ? AND (listened_at IS NULL OR listened_at < ?) AND EXISTS (
			SELECT 1 FROM subscriptions
			JOIN episodes ON episodes.podcast_id = subscriptions.podcast_id
			WHERE subscriptions.user_id = progress.user_id AND episodes.episode_id = progress.episode_id
		)`, listenedAt, userID, episodeID, listenedAt).Error
}
