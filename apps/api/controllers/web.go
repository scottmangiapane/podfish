package controllers

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"podcastapp/api/middleware"
)

// Covers and audio come from anywhere, but scripts and requests only from here.
const webContentPolicy = "default-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; " +
	"img-src * blob: data:; media-src * blob:; object-src 'none'; style-src 'self' 'unsafe-inline'"

// serveWeb handles every path the API doesn't. The app has its own router, so
// pages like /podcasts/123 all load index.html.
func serveWeb(dir string) gin.HandlerFunc {
	var files fs.FS
	if dir != "" {
		files = os.DirFS(dir)
	}
	return func(c *gin.Context) {
		name := strings.TrimPrefix(path.Clean(c.Request.URL.Path), "/")
		isRead := c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead
		if files == nil || !isRead || name == "api" || strings.HasPrefix(name, "api/") {
			middleware.Abort(c, http.StatusNotFound, "Not found")
			return
		}

		info, err := fs.Stat(files, name)
		switch {
		case err == nil && !info.IsDir() && isHashed(name):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		case err == nil && !info.IsDir():
			c.Header("Cache-Control", "no-cache")
		case path.Ext(name) != "":
			middleware.Abort(c, http.StatusNotFound, "Not found")
			return
		default:
			name = "index.html"
			c.Header("Cache-Control", "no-cache")
		}
		c.Header("Content-Security-Policy", webContentPolicy)
		http.ServeFileFS(c.Writer, c.Request, files, name)
	}
}

// These have a hash of their contents in their names, so they never change.
func isHashed(name string) bool {
	return strings.HasPrefix(name, "_expo/static/") || strings.HasPrefix(name, "assets/")
}
