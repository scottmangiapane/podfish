package controllers

import (
	"encoding/json"
	"slices"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

func (a *app) syncQueue(token string, version int64, changes ...gin.H) (int64, []string) {
	a.Helper()
	res, _ := a.request("POST", "/queue/sync", token, gin.H{"version": version, "changes": changes}, 200)
	var data queueSyncResponse
	if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
		a.Fatal(err)
	}
	return data.Version, listedIDs(data.Episodes)
}

func (a *app) list(token, path string) []string {
	a.Helper()
	res, _ := a.request("GET", path, token, nil, 200)
	var episodes []listedEpisode
	if err := json.Unmarshal(res.Body.Bytes(), &episodes); err != nil {
		a.Fatal(err)
	}
	return listedIDs(episodes)
}

// listedIDs keeps null and empty lists apart.
func listedIDs(episodes []listedEpisode) []string {
	if episodes == nil {
		return nil
	}
	ids := []string{}
	for _, episode := range episodes {
		ids = append(ids, episode.EpisodeID)
	}
	return ids
}

func (a *app) expectIDs(got []string, want ...string) {
	a.Helper()
	if !slices.Equal(got, want) {
		a.Fatalf("got %v, want %v", got, want)
	}
}

func queued(action, id, after string) gin.H {
	return gin.H{"action": action, "episode_id": id, "after_id": after}
}

func TestQueueChanges(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 4)
	one, two, three, four := ids[0], ids[1], ids[2], ids[3]

	_, got := a.syncQueue(token, 0, queued("append", one, ""), queued("append", two, ""), queued("insert", three, ""))
	a.expectIDs(got, three, one, two)
	_, got = a.syncQueue(token, 0, queued("append", three, "")) // Already in the queue, so it stays put
	a.expectIDs(got, three, one, two)
	_, got = a.syncQueue(token, 0, queued("insert", three, two))
	a.expectIDs(got, one, two, three)
	_, got = a.syncQueue(token, 0, queued("insert", four, one), queued("insert", two, "missing"))
	a.expectIDs(got, two, one, four, three)
	version, got := a.syncQueue(token, 0, queued("remove", one, ""), queued("append", "missing", ""))
	a.expectIDs(got, two, four, three)

	if same, got := a.syncQueue(token, version); same != version || got != nil {
		t.Errorf("got version %d and %v, want no changes since %d", same, got, version)
	}
	// Retrying after a lost response shouldn't make other devices reload.
	if same, _ := a.syncQueue(token, version, queued("remove", one, "")); same != version {
		t.Errorf("got version %d after a repeated change, want %d", same, version)
	}
	if _, got = a.syncQueue(token, version+50); len(got) != 3 {
		t.Errorf("got %v after a restore, want everything", got)
	}
	a.request("POST", "/queue/sync", token, gin.H{"changes": []gin.H{queued("shuffle", one, "")}}, 422)
	a.request("POST", "/queue/sync", "", gin.H{}, 401)
}

func TestQueueEditsAtOnceAreCombined(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 12)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() { a.syncQueue(token, 0, queued("append", id, "")) })
	}
	wg.Wait()
	if _, got := a.syncQueue(token, 0); len(got) != len(ids) {
		t.Errorf("got %d episodes, want %d", len(got), len(ids))
	}
}

func TestQueueOnlyHasSubscribedEpisodes(t *testing.T) {
	a := newApp(t, nil)
	owner := a.signUp(models.LinkSetup, "owner")
	other := a.signUp(models.LinkInvite, "other")
	id := a.episodeIDs(owner, 1)[0]

	version, _ := a.syncQueue(owner, 0, queued("append", id, ""))
	_, got := a.syncQueue(other, 0, queued("append", id, ""))
	a.expectIDs(got)
	a.sync(other, 0, listened(id, 100, 0))
	a.expectIDs(a.list(other, "/episodes/in-progress"))
	a.expectIDs(a.list(other, "/episodes/new"))

	var episode models.Episode
	a.db.First(&episode)
	a.request("PUT", "/subscriptions/"+episode.PodcastID, other, gin.H{"hide_new": true}, 404)
	a.request("DELETE", "/subscriptions/"+episode.PodcastID, owner, nil, 204)
	if after, got := a.syncQueue(owner, version); after == version || got == nil || len(got) != 0 {
		t.Errorf("got version %d and %v after unsubscribing, want an empty queue", after, got)
	}
}
