package controllers

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"podfish/api/models"

	"github.com/gin-gonic/gin"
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
