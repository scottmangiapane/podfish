package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/feeds"
	"podfish/api/middleware"
)

func bind(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Request is invalid")
		return false
	}
	return true
}

// abortFeed only shares what went wrong if it's about the feed.
func abortFeed(c *gin.Context, action string, err error) {
	var feedErr *feeds.Error
	if errors.As(err, &feedErr) {
		middleware.Abort(c, http.StatusUnprocessableEntity, feedErr.Error())
		return
	}
	middleware.AbortInternal(c, action, err)
}

// finish responds to requests that don't return anything.
func finish(c *gin.Context, action string, err error) {
	if err != nil {
		middleware.AbortInternal(c, action, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// finishChange is for changes to a single row, which may not exist.
func finishChange(c *gin.Context, action, missing string, result *gorm.DB) {
	if result.Error == nil && result.RowsAffected == 0 {
		middleware.Abort(c, http.StatusNotFound, missing)
		return
	}
	finish(c, action, result.Error)
}
