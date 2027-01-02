package controllers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

func audioFeed(t *testing.T) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/audio" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "ID3<script>alert(1)</script>")
			return
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>Show</title><item><title>One</title><guid>1</guid>`+
			`<enclosure url="http://%s/audio" type="audio/mpeg"/></item></channel></rss>`, r.Host)
	}))
	t.Cleanup(server.Close)
	return server
}

func (a *app) follow(token, url string) (podcastID, episodeID string) {
	a.Helper()
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": url}, 201)
	podcastID = podcast["podcast_id"].(string)
	var episode models.Episode
	if err := a.db.First(&episode, "podcast_id = ?", podcastID).Error; err != nil {
		a.Fatal(err)
	}
	return podcastID, episode.EpisodeID
}

func (a *app) waitForSave(token, episodeID string) {
	a.Helper()
	for range 500 {
		if _, episode := a.request("GET", "/episodes/"+episodeID, token, nil, 200); episode["save_state"] == "saved" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.Fatal("the episode was never saved")
}

func TestWhoCanSave(t *testing.T) {
	a := newApp(t, nil)
	admin := a.signUp(models.LinkSetup, "admin")
	friend := a.signUp(models.LinkInvite, "friend")
	podcastID, episodeID := a.follow(friend, audioFeed(t).URL)
	setMode := func(token, mode string, want int) {
		t.Helper()
		a.request("PUT", "/saving/podcasts/"+podcastID, token, gin.H{"mode": mode}, want)
	}
	_, me := a.request("GET", "/users/me", friend, nil, 200)
	trust := "/users/" + me["user_id"].(string)

	setMode(friend, "all", 403)
	a.request("POST", "/saving/episodes/"+episodeID, friend, nil, 403)
	a.request("PUT", trust, friend, gin.H{"is_trusted": true}, 403)
	a.request("PUT", trust, admin, gin.H{}, 422)
	a.request("PUT", "/users/nobody", admin, gin.H{"is_trusted": true}, 404)
	a.request("PUT", trust, admin, gin.H{"is_trusted": true}, 204)

	setMode(friend, "all", 204)
	setMode(friend, "everything", 422)
	a.request("POST", "/saving/episodes/"+episodeID, friend, nil, 204)
	for method, path := range map[string]string{
		"GET": "/saving", "POST": "/saving/podcasts/" + podcastID + "/retry", "DELETE": "/saving/podcasts/" + podcastID} {
		a.request(method, path, friend, nil, 403)
	}
	a.request("DELETE", "/saving/episodes/"+episodeID, friend, nil, 403)

	// Trusted people can't touch podcasts they don't follow, but admins can.
	a.request("DELETE", "/subscriptions/"+podcastID, friend, nil, 204)
	setMode(friend, "off", 404)
	a.request("POST", "/saving/episodes/"+episodeID, friend, nil, 404)
	_, overview := a.request("GET", "/saving", admin, nil, 200)
	podcast := overview["podcasts"].([]any)[0].(map[string]any)
	if podcast["title"] != "Show" || podcast["followers"] != 0.0 || podcast["save_mode"] != "all" || podcast["rss"] != nil {
		t.Errorf("got %v", podcast)
	}
	setMode(admin, "new", 204)
	setMode(admin, "off", 204)

	a.request("PUT", trust, admin, gin.H{"is_trusted": false}, 204)
	setMode(friend, "all", 403)
}

func TestSavedAudio(t *testing.T) {
	a := newApp(t, nil)
	go a.library.Run(t.Context())
	admin := a.signUp(models.LinkSetup, "admin")
	stranger := a.signUp(models.LinkInvite, "stranger")
	podcastID, episodeID := a.follow(admin, audioFeed(t).URL)
	path := "/episodes/" + episodeID + "/audio"
	a.request("GET", path, admin, nil, 404)
	a.request("POST", "/saving/episodes/"+episodeID, admin, nil, 204)
	a.waitForSave(admin, episodeID)

	// Even though the publisher said it's a web page, it's only ever sent as audio.
	res, _ := a.request("GET", path, admin, nil, 200)
	if res.Header().Get("Content-Type") != "audio/mpeg" || res.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("got headers %v", res.Header())
	}
	res, _ = a.request("GET", path, admin, nil, 206, "Range", "bytes=0-2")
	if res.Body.String() != "ID3" {
		t.Errorf("got %q", res.Body)
	}
	a.request("GET", path, "", nil, 401)
	a.request("GET", path, stranger, nil, 404)
	_, overview := a.request("GET", "/saving", admin, nil, 200)
	if podcast := overview["podcasts"].([]any)[0].(map[string]any); podcast["saved"] != 1.0 || podcast["bytes"] != 28.0 {
		t.Errorf("got %v", podcast)
	}

	a.request("DELETE", "/saving/podcasts/"+podcastID, admin, nil, 204)
	a.request("GET", path, admin, nil, 404)
	if _, overview = a.request("GET", "/saving", admin, nil, 200); len(overview["podcasts"].([]any)) != 0 {
		t.Errorf("got %v", overview)
	}
}

func TestDeletingOneSavedEpisode(t *testing.T) {
	a := newApp(t, nil)
	go a.library.Run(t.Context())
	admin := a.signUp(models.LinkSetup, "admin")
	podcastID, episodeID := a.follow(admin, audioFeed(t).URL)
	path := "/saving/episodes/" + episodeID
	a.request("POST", path, admin, nil, 204)
	a.waitForSave(admin, episodeID)

	a.request("DELETE", path, admin, nil, 204)
	a.request("GET", "/episodes/"+episodeID+"/audio", admin, nil, 404)
	a.request("POST", "/saving/podcasts/"+podcastID+"/retry", admin, nil, 204) // It didn't fail, so it stays deleted.
	if _, episode := a.request("GET", "/episodes/"+episodeID, admin, nil, 200); episode["save_state"] != "" {
		t.Errorf("got %v, want it deleted", episode["save_state"])
	}
	a.request("DELETE", "/saving/episodes/nothing", admin, nil, 404)
}

func TestStoppingAFeed(t *testing.T) {
	a := newApp(t, nil)
	go a.library.Run(t.Context())
	admin := a.signUp(models.LinkSetup, "admin")
	friend := a.signUp(models.LinkInvite, "friend")
	podcastID, episodeID := a.follow(admin, audioFeed(t).URL)
	a.request("POST", "/saving/episodes/"+episodeID, admin, nil, 204)
	a.waitForSave(admin, episodeID)
	isLastCopy := func() bool {
		_, episode := a.request("GET", "/episodes/"+episodeID, admin, nil, 200)
		return episode["is_last_copy"] == true
	}
	if isLastCopy() {
		t.Error("it's still in the feed")
	}

	path := "/podcasts/" + podcastID
	a.request("PUT", path, friend, gin.H{"check_feed": false}, 403)
	a.request("PUT", path, admin, gin.H{}, 422)
	a.request("PUT", "/podcasts/nothing", admin, gin.H{"check_feed": false}, 404)
	a.request("PUT", path, admin, gin.H{"check_feed": false}, 204)
	_, podcast := a.request("GET", "/subscriptions/"+podcastID, admin, nil, 200)
	_, overview := a.request("GET", "/saving", admin, nil, 200)
	saved := overview["podcasts"].([]any)[0].(map[string]any)
	if podcast["check_feed"] != false || saved["check_feed"] != false || saved["has_feed"] != true || saved["removed"] != 1.0 || !isLastCopy() {
		t.Errorf("got %v and %v", podcast, saved)
	}

	a.db.Model(&models.Episode{}).Where("episode_id = ?", episodeID).Update("audio_url", "")
	a.request("POST", "/saving/episodes/"+episodeID, admin, nil, 422) // There's nowhere to get it from.
}
