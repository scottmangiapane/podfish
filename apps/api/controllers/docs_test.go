package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"podcastapp/api/config"
)

func TestDocs(t *testing.T) {
	get := func(a *app, path string) *httptest.ResponseRecorder {
		res := httptest.NewRecorder()
		a.router.ServeHTTP(res, httptest.NewRequest("GET", path, http.NoBody))
		return res
	}
	if res := get(newApp(t, nil), "/api/docs/"); res.Code != 404 {
		t.Errorf("got %d, want them to be off by default", res.Code)
	}

	a := newApp(t, func(cfg *config.Config) { cfg.APIDocs = true })
	for path, want := range map[string]string{
		"":                     "<title>Podcast API",
		"start.js":             "SwaggerUIBundle(",
		"swagger-ui-bundle.js": "",
		"swagger-ui.css":       ".swagger-ui",
		"swagger.yaml":         "/auth/sign-in:",
	} {
		if res := get(a, "/api/docs/"+path); res.Code != 200 || !strings.Contains(res.Body.String(), want) {
			t.Errorf("%q: got %d", path, res.Code)
		}
	}
	if res := get(a, "/api/docs/docs.go"); res.Code != 404 {
		t.Errorf("docs.go: got %d, want 404", res.Code)
	}
}
