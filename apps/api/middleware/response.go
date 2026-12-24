package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Abort(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}

// AbortInternal logs what happened but doesn't share it with the user.
func AbortInternal(c *gin.Context, action string, err error) {
	log.Printf("Failed to %s: %v", action, err)
	Abort(c, http.StatusInternalServerError, "Failed to "+action)
}
