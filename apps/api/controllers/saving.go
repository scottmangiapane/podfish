package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/middleware"
	"podfish/api/models"
)

type savedPodcast struct {
	PodcastID string `json:"podcast_id"`
	Title     string `json:"title"`
	SaveMode  string `json:"save_mode"`
	Followers int    `json:"followers"`
	Saved     int    `json:"saved"`
	Waiting   int    `json:"waiting"`
	Failed    int    `json:"failed"`
	Error     string `json:"error"`   // from one of the failures
	Bytes     int64  `json:"bytes"`   // used by all of its files
	Removed   int    `json:"removed"` // saved episodes that are no longer in the feed
}

type savingResponse struct {
	Problem  string         `json:"problem"` // that keeps anything from being saved
	Free     uint64         `json:"free"`    // in bytes
	Podcasts []savedPodcast `json:"podcasts"`
}

// @Tags saving
// @Summary Get an overview of what's saved on the server
// @Router /saving [get]
// @Success 200 {object} controllers.savingResponse
func (ctl *Controller) GetSaving(c *gin.Context) {
	res := savingResponse{Podcasts: []savedPodcast{}}
	// This leaves out feed URLs, since admins may not follow all of these.
	err := ctl.db.Table("podcasts").
		Select(`podcasts.podcast_id, podcasts.title, podcasts.save_mode,
			(SELECT COUNT(*) FROM subscriptions WHERE subscriptions.podcast_id = podcasts.podcast_id) AS followers,
			COALESCE(SUM(saved.path <> ''), 0) AS saved,
			COALESCE(SUM(saved.next_attempt_at IS NOT NULL), 0) AS waiting,
			COALESCE(SUM(saved.next_attempt_at IS NULL AND saved.error <> ''), 0) AS failed,
			COALESCE(MAX(saved.error), '') AS error,
			COALESCE(SUM(saved.size), 0) AS bytes,
			COALESCE(SUM(saved.path <> '' AND NOT saved.in_feed), 0) AS removed`).
		Joins(`LEFT JOIN (SELECT saved_episodes.*, episodes.podcast_id, episodes.in_feed FROM saved_episodes
			JOIN episodes ON episodes.episode_id = saved_episodes.episode_id) saved ON saved.podcast_id = podcasts.podcast_id`).
		Group("podcasts.podcast_id").
		Having("podcasts.save_mode <> ? OR saved > 0 OR waiting > 0 OR failed > 0", models.SaveOff).
		Order("bytes DESC, LOWER(podcasts.title)").
		Find(&res.Podcasts).Error
	if err != nil {
		middleware.AbortInternal(c, "get saved podcasts", err)
		return
	}
	if problem := ctl.library.Check(); problem != nil {
		res.Problem = problem.Error()
	}
	res.Free, _ = ctl.library.Free()
	c.JSON(http.StatusOK, res)
}

type saveSettings struct {
	Mode string `json:"mode" binding:"oneof=off new all"`
}

// @Tags saving
// @Summary Choose which of a podcast's episodes to save on the server
// @Router /saving/podcasts/{id} [put]
// @Param id path string true "Podcast ID"
// @Param request body controllers.saveSettings true "Request body"
// @Success 204
func (ctl *Controller) PutSavedPodcast(c *gin.Context) {
	var req saveSettings
	if !bind(c, &req) {
		return
	}
	// Admins can also change podcasts that others have set up.
	query := ctl.db.Table("podcasts")
	if !middleware.GetSession(c).User.IsAdmin {
		query = subscribed(ctl.db, middleware.GetUserID(c), "podcasts")
	}
	var count int64
	if err := query.Where("podcasts.podcast_id = ?", c.Param("id")).Count(&count).Error; err != nil {
		middleware.AbortInternal(c, "get podcast", err)
		return
	}
	if count == 0 {
		middleware.Abort(c, http.StatusNotFound, "Podcast not found")
		return
	}
	finish(c, "change what's saved", ctl.library.SetMode(c.Param("id"), req.Mode))
}

// @Tags saving
// @Summary Stop saving a podcast and delete its files
// @Router /saving/podcasts/{id} [delete]
// @Param id path string true "Podcast ID"
// @Success 204
func (ctl *Controller) DeleteSavedPodcast(c *gin.Context) {
	finish(c, "delete saved episodes", ctl.library.RemovePodcast(c.Param("id")))
}

// @Tags saving
// @Summary Try again to save a podcast's failed episodes
// @Router /saving/podcasts/{id}/retry [post]
// @Param id path string true "Podcast ID"
// @Success 204
func (ctl *Controller) PostSavedPodcastRetry(c *gin.Context) {
	finish(c, "try again", ctl.library.Retry(c.Param("id")))
}

// @Tags saving
// @Summary Save an episode on the server, or replace its file with a new download
// @Router /saving/episodes/{id} [post]
// @Param id path string true "Episode ID"
// @Success 204
func (ctl *Controller) PostSavedEpisode(c *gin.Context) {
	if episode, ok := ctl.findEpisode(c, c.Param("id")); ok {
		finish(c, "save episode", ctl.library.Request(episode.EpisodeID))
	}
}

// @Tags saving
// @Summary Delete an episode's file from the server, or cancel saving it
// @Router /saving/episodes/{id} [delete]
// @Param id path string true "Episode ID"
// @Success 204
func (ctl *Controller) DeleteSavedEpisode(c *gin.Context) {
	if episode, ok := ctl.findEpisode(c, c.Param("id")); ok {
		finish(c, "delete saved episode", ctl.library.Remove(episode.EpisodeID))
	}
}

func finish(c *gin.Context, action string, err error) {
	if err != nil {
		middleware.AbortInternal(c, action, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Tags episodes
// @Summary Get our copy of an episode's audio
// @Router /episodes/{id}/audio [get]
// @Param id path string true "Episode ID"
// @Produce octet-stream
// @Success 200 {file} file
func (ctl *Controller) GetEpisodeAudio(c *gin.Context) {
	episode, ok := ctl.findEpisode(c, c.Param("id"))
	if !ok {
		return
	}
	var saved models.SavedEpisode
	err := ctl.db.First(&saved, "episode_id = ? AND path <> ''", episode.EpisodeID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.Abort(c, http.StatusNotFound, "Episode isn't saved")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "get saved episode", err)
		return
	}
	file, err := ctl.library.Open(saved)
	if errors.Is(err, os.ErrNotExist) { // Such as when a drive isn't connected.
		middleware.Abort(c, http.StatusNotFound, "Episode isn't available")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "open saved episode", err)
		return
	}
	defer file.Close()
	// The file came from a stranger, so browsers must never treat it as anything but
	// audio. The other headers for that are the same for every response.
	c.Header("Content-Type", saved.ContentType)
	c.Header("Cache-Control", "private, no-cache")
	// Apps use the prefix to tell our copies apart from the publisher's.
	c.Header("ETag", fmt.Sprintf(`"podfish-%s-%d"`, saved.EpisodeID, saved.SavedAt.UnixMicro()))
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, file)
}
