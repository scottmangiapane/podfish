package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/config"
	"podfish/api/covers"
	"podfish/api/directory"
	"podfish/api/feeds"
	"podfish/api/httpclient"
	"podfish/api/internal/testdb"
	"podfish/api/library"
	"podfish/api/security"
)

const password = "correct horse"

type app struct {
	*testing.T
	cfg     config.Config
	db      *gorm.DB
	library *library.Library
	router  http.Handler
}

func newApp(t *testing.T, change func(*config.Config)) *app {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{PublicURL: "https://pods.example.com", WebOrigin: "https://web.example.com"}
	if change != nil {
		change(&cfg)
	}
	db := testdb.Open(t)
	client := httpclient.New(netip.MustParsePrefix("127.0.0.0/8"))
	store, err := covers.NewStore(db, t.TempDir(), client)
	if err != nil {
		t.Fatal(err)
	}
	lib := library.New(db, t.TempDir(), client, store)
	router, err := NewRouter(cfg, db, directory.New(client, cfg.PodcastIndexURL, cfg.PodcastIndexKey, cfg.PodcastIndexSecret), feeds.NewService(db, time.Hour, client), store, lib)
	if err != nil {
		t.Fatal(err)
	}
	return &app{T: t, cfg: cfg, db: db, library: lib, router: router}
}

func (a *app) request(method, path, token string, body any, want int, headers ...string) (*httptest.ResponseRecorder, map[string]any) {
	a.Helper()
	var payload string
	if s, ok := body.(string); ok {
		payload = s
	} else if body != nil {
		bytes, _ := json.Marshal(body)
		payload = string(bytes)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res := httptest.NewRecorder()
	a.router.ServeHTTP(res, req)
	if res.Code != want {
		a.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
	}
	var data map[string]any
	json.Unmarshal(res.Body.Bytes(), &data)
	return res, data
}

func (a *app) link(kind string) string {
	a.Helper()
	url, err := security.CreateLink(a.db, a.cfg.PublicURL, kind, nil)
	if err != nil {
		a.Fatal(err)
	}
	return tokenFrom(url)
}

func (a *app) signUp(kind, username string) string {
	a.Helper()
	_, data := a.request("POST", "/auth/sign-up", "", gin.H{
		"token": a.link(kind), "username": username, "password": password, "use_token": true}, 201)
	return data["token"].(string)
}

func (a *app) signIn(username, password string, want int) string {
	a.Helper()
	_, data := a.request("POST", "/auth/sign-in", "", gin.H{"username": username, "password": password, "use_token": true}, want)
	token, _ := data["token"].(string)
	return token
}

func tokenFrom(url string) string {
	_, token, _ := strings.Cut(url, "#token=")
	return token
}

func feedServer(t *testing.T, episodes int) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Show</title>`)
		for i := range episodes {
			// Pairs share a date, to check that paging doesn't skip any.
			fmt.Fprintf(w, `<item><title>%d</title><guid>%d</guid><pubDate>Tue, %02d Dec 2026 10:00:00 GMT</pubDate>`+
				`<enclosure url="https://example.com/%d.mp3?secret=1" type="audio/mpeg"/></item>`, i, i, i/2+1, i)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	t.Cleanup(server.Close)
	return server
}
