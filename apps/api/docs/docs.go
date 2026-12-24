// Package docs serves a page for browsing and trying out the API.
package docs

import (
	"embed"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	swagger "github.com/swaggo/files/v2"
)

// The viewer needs inline styles, but its scripts and requests stay on this server.
const contentPolicy = "default-src 'none'; base-uri 'none'; connect-src 'self'; form-action 'none'; " +
	"frame-ancestors 'none'; img-src 'self' data:; script-src 'self'; style-src 'self' 'unsafe-inline'"

//go:embed index.html start.js swagger.yaml
var files embed.FS

// Handler expects a route that ends in "/*file".
func Handler(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Security-Policy", contentPolicy)
	switch name := strings.TrimPrefix(c.Param("file"), "/"); name {
	case "":
		c.FileFromFS("/", http.FS(files)) // Serves index.html
	case "start.js", "swagger.yaml":
		c.FileFromFS(name, http.FS(files))
	case "favicon-32x32.png", "swagger-ui-bundle.js", "swagger-ui.css":
		c.FileFromFS(name, http.FS(swagger.FS))
	default:
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Not found"})
	}
}
