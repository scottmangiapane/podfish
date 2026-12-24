package controllers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServeWeb(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "web")
	for name, body := range map[string]string{
		"secret.txt":                  "secret",
		"web/index.html":              "page",
		"web/_expo/static/js/app.js":  "script",
		"web/assets/fonts/font.1.ttf": "font",
	} {
		file := filepath.Join(parent, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.NoRoute(serveWeb(dir))

	for _, test := range []struct {
		method, path string
		code         int
		body, cache  string
	}{
		{"GET", "/", 200, "page", "no-cache"},
		{"GET", "/podcasts/123", 200, "page", "no-cache"},
		{"GET", "/assets", 200, "page", "no-cache"},
		{"GET", "/_expo/static/js/app.js", 200, "script", "immutable"},
		{"GET", "/assets/fonts/font.1.ttf", 200, "font", "immutable"},
		{"GET", "/_expo/static/js/old.js", 404, "Not found", ""},
		{"GET", "/../secret.txt", 404, "Not found", ""},
		{"GET", "/%2e%2e/secret.txt", 404, "Not found", ""},
		{"GET", "/api/v1/nope", 404, "Not found", ""},
		{"POST", "/", 404, "Not found", ""},
	} {
		res := httptest.NewRecorder()
		r.ServeHTTP(res, httptest.NewRequest(test.method, test.path, http.NoBody))
		if res.Code != test.code || !strings.Contains(res.Body.String(), test.body) ||
			!strings.Contains(res.Header().Get("Cache-Control"), test.cache) {
			t.Errorf("%s %s = %d %q (cache %q)", test.method, test.path, res.Code, res.Body, res.Header().Get("Cache-Control"))
		}
	}
}
