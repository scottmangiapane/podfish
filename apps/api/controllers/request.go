package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"podcastapp/api/middleware"
)

func bind(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Request is invalid")
		return false
	}
	return true
}
