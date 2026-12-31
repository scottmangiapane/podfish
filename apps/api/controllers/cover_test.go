package controllers

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

func TestCovers(t *testing.T) {
	images := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			w.WriteHeader(500)
			return
		}
		cover := image.NewRGBA(image.Rect(0, 0, 10, 10))
		draw.Draw(cover, cover.Bounds(), image.NewUniform(color.RGBA{R: 200, A: 255}), image.Point{}, draw.Src)
		png.Encode(w, cover)
	}))
	defer images.Close()
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	other := a.signUp(models.LinkInvite, "friend")
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(t, 1).URL}, 201)
	var episode models.Episode
	if err := a.db.First(&episode).Error; err != nil {
		t.Fatal(err)
	}
	podcastCover := "/subscriptions/" + podcast["podcast_id"].(string) + "/cover"
	episodeCover := "/episodes/" + episode.EpisodeID + "/cover"

	a.request("GET", podcastCover, token, nil, 404) // Has none
	a.db.Model(&models.Podcast{}).Where("1 = 1").Update("image_url", images.URL+"/podcast")
	a.request("GET", podcastCover, "", nil, 401)
	a.request("GET", podcastCover, other, nil, 404)
	a.request("GET", episodeCover, other, nil, 404)
	res, _ := a.request("GET", podcastCover, token, nil, 200)
	etag := res.Header().Get("ETag")
	if res.Header().Get("Content-Type") != "image/jpeg" || etag == "" {
		t.Fatalf("unexpected headers: %v", res.Header())
	}
	a.request("GET", podcastCover, token, nil, 304, "If-None-Match", etag)

	a.request("GET", episodeCover+"/color", other, nil, 404)
	if _, body := a.request("GET", episodeCover+"/color", token, nil, 200); !strings.HasPrefix(body["color"].(string), "#c") {
		t.Errorf("got %v, want a red", body["color"])
	}

	res, _ = a.request("GET", episodeCover, token, nil, 200)
	if res.Header().Get("ETag") != etag {
		t.Fatal("an episode without a cover should use the podcast's")
	}
	a.sync(token, 0, heard(episode.EpisodeID, 10, 0, 0))
	a.request("DELETE", strings.TrimSuffix(podcastCover, "/cover"), token, nil, 204)
	a.request("GET", podcastCover, token, nil, 404)
	a.request("GET", episodeCover, token, nil, 200) // It's still in their history.
	a.request("POST", strings.TrimSuffix(podcastCover, "/cover"), token, nil, 201)
	a.db.Model(&episode).Update("image_url", images.URL+"/broken")
	res, _ = a.request("GET", episodeCover, token, nil, 502)
	if res.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("failures shouldn't be cached")
	}
	a.request("GET", episodeCover+"/color", token, nil, 502)
}

func TestAppsHearAboutChangedCovers(t *testing.T) {
	var shade atomic.Int32
	images := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cover := image.NewGray(image.Rect(0, 0, 10, 10))
		draw.Draw(cover, cover.Bounds(), image.NewUniform(color.Gray{Y: uint8(shade.Load())}), image.Point{}, draw.Src)
		png.Encode(w, cover)
	}))
	defer images.Close()
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(t, 1).URL}, 201)
	path := "/subscriptions/" + podcast["podcast_id"].(string)
	a.db.Model(&models.Podcast{}).Where("1 = 1").Update("image_url", images.URL)
	before, _ := a.request("GET", path+"/cover", token, nil, 200)
	etag := before.Header().Get("ETag")

	shade.Store(200)
	a.db.Model(&models.Cover{}).Where("1 = 1").Update("checked_at", time.Now().UTC().AddDate(0, 0, -8))
	a.request("GET", path+"/cover", token, nil, 200)
	for deadline := time.Now().Add(5 * time.Second); podcast["image_url"] != images.URL+"#1"; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("got %v, want a new address", podcast["image_url"])
		}
		_, podcast = a.request("GET", path, token, nil, 200)
	}
	for _, path := range []string{"/subscriptions", "/episodes"} {
		if res, _ := a.request("GET", path, token, nil, 200); !strings.Contains(res.Body.String(), images.URL+"#1") {
			t.Errorf("%s has the old address: %s", path, res.Body)
		}
	}
	after, _ := a.request("GET", path+"/cover", token, nil, 200, "If-None-Match", etag)
	if after.Body.String() == before.Body.String() {
		t.Error("still got the old cover")
	}
}
