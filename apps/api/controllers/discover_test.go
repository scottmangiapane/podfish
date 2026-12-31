package controllers

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/config"
	"podfish/api/models"
)

// fakeIndex stands in for Podcast Index. Every podcast's feed is at rss.
func fakeIndex(t *testing.T, rss string) (url string, requests *[]string) {
	requests = &[]string{}
	var mu sync.Mutex // Popular podcasts are looked up a few requests at a time.
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cover.png" {
			png.Encode(w, image.NewRGBA(image.Rect(0, 0, 10, 10)))
			return
		}
		want := fmt.Sprintf("%x", sha1.Sum([]byte("key"+"secret"+r.Header.Get("X-Auth-Date"))))
		if r.Header.Get("X-Auth-Key") != "key" || r.Header.Get("Authorization") != want || r.UserAgent() == "" {
			w.WriteHeader(401)
			return
		}
		mu.Lock()
		*requests = append(*requests, r.URL.String())
		mu.Unlock()
		switch {
		case r.URL.Path == "/podcasts/byfeedid" && r.URL.Query().Get("id") == "7":
			fmt.Fprintf(w, `{"status":"true","feed":{"id":7,"url":%q,"title":"Listed","author":"Someone"}}`, rss)
		case r.URL.Path == "/podcasts/byfeedid":
			fmt.Fprint(w, `{"status":"true","feed":[]}`)
		case r.URL.Query().Get("q") == "broken":
			w.WriteHeader(500)
		default:
			fmt.Fprintf(w, `{"status":"true","feeds":[
				{"id":7,"url":%q,"title":"<b>A &amp; B</b>","author":"Someone","artwork":"%s/cover.png","dead":0},
				{"id":8,"url":%q,"title":"Same feed"},
				{"id":9,"url":"javascript:alert(1)","title":"Bad address"},
				{"id":10,"url":"https://example.com/dead","title":"Gone","dead":1}]}`, rss, server.URL, rss)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, requests
}

func newDiscoverApp(t *testing.T, rss string) (*app, *[]string) {
	url, requests := fakeIndex(t, rss)
	return newApp(t, func(cfg *config.Config) {
		cfg.PodcastIndexKey, cfg.PodcastIndexSecret, cfg.PodcastIndexURL = "key", "secret", url
	}), requests
}

func (a *app) discover(path, token string) []map[string]any {
	a.Helper()
	res, _ := a.request("GET", path, token, nil, 200)
	var podcasts []map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &podcasts); err != nil {
		a.Fatal(err)
	}
	return podcasts
}

func TestDiscoverWithoutAKey(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	if _, res := a.request("GET", "/discover", token, nil, 200); res["is_enabled"] != false {
		t.Errorf("got %v", res)
	}
	for _, path := range []string{"/discover/search?q=a", "/discover/popular?category=All", "/discover/podcasts/7", "/discover/covers/abc"} {
		a.request("GET", path, token, nil, 404)
	}
}

func TestDiscoverSearchAndPopular(t *testing.T) {
	a, requests := newDiscoverApp(t, "https://example.com/feed")
	a.request("GET", "/discover/popular?category=All", "", nil, 401)
	token := a.signUp(models.LinkSetup, "scott")
	if _, res := a.request("GET", "/discover", token, nil, 200); res["is_enabled"] != true {
		t.Errorf("got %v", res)
	}
	found := a.discover("/discover/search?q=a+%26+b", token)
	if len(found) != 1 || found[0]["title"] != "A & B" || found[0]["rss"] != "https://example.com/feed" {
		t.Errorf("got %v", found)
	}
	if got := strings.Join(*requests, " "); got != "/search/byterm?max=60&q=a+%26+b" {
		t.Errorf("got requests %v", got)
	}
	if found := a.discover("/discover/popular?category=True+crime", token); len(found) != 1 {
		t.Errorf("got %v", found)
	}
	a.request("GET", "/discover/popular?category=Other", token, nil, 404)
	a.request("GET", "/discover/search?q=+", token, nil, 422)
	a.request("GET", "/discover/search?q="+strings.Repeat("a", 201), token, nil, 422)
	if _, res := a.request("GET", "/discover/search?q=broken", token, nil, 502); !strings.Contains(res["error"].(string), "Podcast Index") {
		t.Errorf("got %v", res)
	}
}

func TestDiscoverCovers(t *testing.T) {
	a, _ := newDiscoverApp(t, "https://example.com/feed")
	token := a.signUp(models.LinkSetup, "scott")
	cover := a.discover("/discover/popular?category=All", token)[0]["cover_token"].(string)
	res, _ := a.request("GET", "/discover/covers/"+cover, token, nil, 200)
	if !bytes.HasPrefix(res.Body.Bytes(), []byte{0xff, 0xd8}) {
		t.Error("should be a new JPEG")
	}
	a.request("GET", "/discover/covers/"+cover[1:], token, nil, 404)
	a.request("GET", "/discover/covers/"+cover, "", nil, 401)
}

func TestDiscoverPreviewSavesNothing(t *testing.T) {
	a, _ := newDiscoverApp(t, feedServer(t, 25).URL)
	token := a.signUp(models.LinkSetup, "scott")
	_, preview := a.request("GET", "/discover/podcasts/7", token, nil, 200)
	episodes := preview["episodes"].([]any)
	latest := episodes[0].(map[string]any)
	if preview["title"] != "Show" || preview["author"] != "Someone" || preview["episode_count"] != 25.0 || len(episodes) != 10 || latest["title"] != "24" {
		t.Errorf("got %v", preview)
	}
	if _, ok := latest["audio_url"]; ok {
		t.Error("shouldn't have the audio")
	}
	var count int64
	if a.db.Model(&models.Podcast{}).Count(&count); count != 0 {
		t.Errorf("saved %d podcasts", count)
	}
	a.request("GET", "/discover/podcasts/8", token, nil, 404)
	a.request("GET", "/discover/podcasts/abc", token, nil, 404)
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": preview["rss"]}, 201)
	if podcast["title"] != "Show" {
		t.Errorf("got %v", podcast)
	}
}

func TestDiscoverPreviewCannotReachPrivateAddresses(t *testing.T) {
	a, _ := newDiscoverApp(t, "http://192.168.1.1/feed")
	token := a.signUp(models.LinkSetup, "scott")
	if _, res := a.request("GET", "/discover/podcasts/7", token, nil, 422); res["error"] != "That address is not allowed" {
		t.Errorf("got %v", res)
	}
}

func TestDiscoverLimitsEachPerson(t *testing.T) {
	a, _ := newDiscoverApp(t, "https://example.com/feed")
	admin, other := a.signUp(models.LinkSetup, "scott"), a.signUp(models.LinkInvite, "alex")
	for range 100 {
		a.request("GET", "/discover/popular?category=All", admin, nil, 200)
	}
	a.request("GET", "/discover/popular?category=All", admin, nil, 429)
	a.request("GET", "/discover/popular?category=All", other, nil, 200)
}
