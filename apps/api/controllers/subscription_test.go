package controllers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

func TestUsersOnlySeeTheirOwnPodcasts(t *testing.T) {
	a := newApp(t, nil)
	private := feedServer(t, 3).URL + "/?token=secret"
	owner := a.signUp(models.LinkInvite, "owner")
	other := a.signUp(models.LinkInvite, "other")
	_, podcast := a.request("POST", "/subscriptions", owner, gin.H{"rss": private}, 201)
	podcastID := podcast["podcast_id"].(string)
	var episode models.Episode
	a.db.First(&episode)

	a.request("GET", "/subscriptions/"+podcastID, owner, nil, 200)
	a.db.Model(&episode).Update("description", "<p>Notes</p>")
	_, details := a.request("GET", "/episodes/"+episode.EpisodeID, owner, nil, 200)
	if details["description"] != "<p>Notes</p>" || details["podcast_title"] != podcast["title"] || details["audio_url"] != episode.AudioURL {
		t.Errorf("unexpected details: %v", details)
	}

	a.request("GET", "/subscriptions/"+podcastID, other, nil, 404)
	a.request("DELETE", "/subscriptions/"+podcastID, other, nil, 404)
	a.request("GET", "/episodes/"+episode.EpisodeID, other, nil, 404)
	a.request("GET", "/episodes?cursor="+episode.EpisodeID, other, nil, 404)
	for _, path := range []string{"/subscriptions", "/episodes", "/episodes?podcast_id=" + podcastID} {
		if res, _ := a.request("GET", path, other, nil, 200); res.Body.String() != "[]" {
			t.Errorf("%s leaked: %s", path, res.Body)
		}
		a.request("GET", path, "", nil, 401)
	}

	a.request("DELETE", "/subscriptions/"+podcastID, owner, nil, 204)
	a.request("GET", "/episodes/"+episode.EpisodeID, owner, nil, 404)
}

func TestInvalidFeedsAreRejected(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html></html>") }))
	defer page.Close()
	for _, rss := range []string{page.URL, "file:///etc/passwd", "nope", "http://127.0.0.1:1/"} {
		a.request("POST", "/subscriptions", token, gin.H{"rss": rss}, 422)
	}
	var count int64
	a.db.Model(&models.Podcast{}).Count(&count)
	if count != 0 {
		t.Errorf("%d invalid podcasts were saved", count)
	}
}

func TestImport(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	opml := `<opml><body><outline text="A" xmlUrl="https://example.com/a"/><outline text="B" xmlUrl="ftp://x"/></body></opml>`
	_, first := a.request("POST", "/subscriptions/import", token, opml, 200)
	_, second := a.request("POST", "/subscriptions/import", token, opml, 200)
	if first["added"] != 1.0 || first["invalid"] != 1.0 || second["added"] != 0.0 || second["already_subscribed"] != 1.0 {
		t.Errorf("got %v then %v", first, second)
	}
	a.request("POST", "/subscriptions/import", token, "nope", 422)
	a.request("POST", "/subscriptions/import", "", opml, 401)
}
