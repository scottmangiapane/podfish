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
