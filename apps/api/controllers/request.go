package controllers

import (
	"net/http"
	"net/mail"
	"strings"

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

// parseEmail returns nil for an empty string, since emails are optional.
func parseEmail(input string) (*string, bool) {
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return nil, true
	}
	address, err := mail.ParseAddress(input)
	if err != nil || address.Address != input || len(input) > 254 {
		return nil, false
	}
	return &input, true
}
