package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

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
	Removed   int    `json:"removed"` // saved episodes that may not be available anywhere else
	CheckFeed bool   `json:"check_feed"`
	HasFeed   bool   `json:"has_feed"` // or whether its address is unknown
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
		Select(`podcasts.podcast_id, COALESCE(NULLIF(podcasts.title, ''), 'Untitled') AS title, podcasts.save_mode,
			podcasts.check_feed, podcasts.rss <> '' AS has_feed,
			(SELECT COUNT(*) FROM subscriptions WHERE subscriptions.podcast_id = podcasts.podcast_id) AS followers,
			COALESCE(SUM(saved.path <> ''), 0) AS saved,
			COALESCE(SUM(saved.next_attempt_at IS NOT NULL), 0) AS waiting,
			COALESCE(SUM(saved.next_attempt_at IS NULL AND saved.error <> ''), 0) AS failed,
			COALESCE(MAX(saved.error), '') AS error,
			COALESCE(SUM(saved.size), 0) AS bytes,
			COALESCE(SUM(saved.path <> '' AND NOT (saved.in_feed AND podcasts.check_feed)), 0) AS removed`).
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
		if episode.AudioURL == "" {
			middleware.Abort(c, http.StatusUnprocessableEntity, "This episode was imported, so it can't be downloaded again")
			return
		}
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
