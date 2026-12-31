package controllers

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

func (a *app) history(token string) []listedEpisode {
	a.Helper()
	res, _ := a.request("GET", "/episodes/history", token, nil, 200)
	var episodes []listedEpisode
	if err := json.Unmarshal(res.Body.Bytes(), &episodes); err != nil {
		a.Fatal(err)
	}
	return episodes
}

func heard(id string, position, ageMS, listenedAgeMS int) gin.H {
	change := listened(id, position, ageMS)
	change["listened_age_ms"] = listenedAgeMS
	return change
}

func TestHistory(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 4)
	a.expectIDs(a.list(token, "/episodes/history"))

	// Marking an episode as played, or an older app, doesn't say when someone listened.
	a.sync(token, 0, listened(ids[3], 10, 0), heard(ids[0], 10, 5000, 5000), heard(ids[1], 10, 3000, 3000))
	a.expectIDs(a.list(token, "/episodes/history"), ids[1], ids[0])

	// Listening again moves it to the top.
	a.sync(token, 0, heard(ids[0], 20, 1000, 1000))
	a.expectIDs(a.list(token, "/episodes/history"), ids[0], ids[1])

	// Marking it as played later keeps its place.
	a.sync(token, 0, listened(ids[1], 0, 0))
	a.expectIDs(a.list(token, "/episodes/history"), ids[0], ids[1])
	if got := a.history(token)[0]; got.ListenedAt == nil || got.NotSubscribed || got.AudioURL == "" {
		t.Errorf("got %+v, want something to play", got)
	}
	a.request("POST", "/progress/sync", token, gin.H{"changes": []gin.H{heard(ids[0], 1, 0, -1)}}, 422)
}

func TestHistoryKeepsListeningThatSyncsLate(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 2)
	a.sync(token, 0, heard(ids[1], 5, 60_000, 60_000))
	a.sync(token, 0, listened(ids[0], 0, 1000)) // Marked as played on another device.

	// The progress is too old to use, but it was still listened to.
	_, got := a.sync(token, 0, heard(ids[0], 300, 30_000, 30_000))
	if got[ids[0]].Position != 0 {
		t.Errorf("got %v, want the newer progress", got[ids[0]])
	}
	a.expectIDs(a.list(token, "/episodes/history"), ids[0], ids[1])

	// Older listening can't move it down.
	a.sync(token, 0, heard(ids[0], 300, 90_000, 90_000))
	a.expectIDs(a.list(token, "/episodes/history"), ids[0], ids[1])
}

func TestHistoryAfterUnsubscribing(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	friend := a.signUp(models.LinkInvite, "friend")
	id := a.episodeIDs(token, 1)[0]
	a.sync(token, 0, heard(id, 10, 0, 0))
	path := "/subscriptions/" + a.history(token)[0].PodcastID
	a.request("DELETE", path, token, nil, 204)

	got := a.history(token)
	if len(got) != 1 || !got[0].NotSubscribed || got[0].AudioURL != "" || got[0].Title == "" {
		t.Fatalf("got %+v, want an episode that can't be played", got)
	}
	a.request("GET", "/episodes/"+id, token, nil, 404)

	// Knowing an episode's ID isn't enough to find out about someone else's podcast.
	a.sync(friend, 0, heard(id, 10, 0, 0))
	a.expectIDs(a.list(friend, "/episodes/history"))
	a.request("POST", path, friend, nil, 404)

	a.request("POST", path, token, nil, 201)
	a.request("POST", path, token, nil, 201)
	if got := a.history(token); got[0].NotSubscribed || got[0].AudioURL == "" {
		t.Errorf("got %+v, want something to play", got[0])
	}
	a.request("GET", "/episodes/"+id, token, nil, 200)
}
