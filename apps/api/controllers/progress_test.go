package controllers

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"podfish/api/models"
)

type progressMap map[string]models.Progress

func (a *app) sync(token string, since int64, changes ...gin.H) (int64, progressMap) {
	a.Helper()
	res, _ := a.request("POST", "/progress/sync", token, gin.H{"since": since, "changes": changes}, 200)
	var data progressSyncResponse
	if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
		a.Fatal(err)
	}
	found := progressMap{}
	for _, change := range data.Changes {
		found[change.EpisodeID] = change
	}
	return data.Version, found
}

func (a *app) expect(got progressMap, want ...models.Progress) {
	a.Helper()
	wanted := progressMap{}
	for _, change := range want {
		wanted[change.EpisodeID] = change
	}
	if !reflect.DeepEqual(got, wanted) {
		a.Fatalf("got %v, want %v", got, wanted)
	}
}

func listened(id string, position int, ageMS int) gin.H {
	return gin.H{"episode_id": id, "position": position, "played": false, "age_ms": ageMS}
}

func (a *app) episodeIDs(token string, count int) []string {
	a.Helper()
	a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(a.T, count).URL}, 201)
	res, _ := a.request("GET", "/episodes", token, nil, 200)
	var episodes []models.Episode
	json.Unmarshal(res.Body.Bytes(), &episodes)
	var ids []string
	for _, episode := range episodes {
		ids = append(ids, episode.EpisodeID)
	}
	return ids
}

func TestProgressSyncsBetweenDevices(t *testing.T) {
	a := newApp(t, nil)
	phone := a.signUp(models.LinkSetup, "scott")
	laptop := a.signIn("scott", password, 200)
	ids := a.episodeIDs(phone, 2)
	first, second := ids[0], ids[1]

	phoneVersion, _ := a.sync(phone, 0, listened(first, 100, 0))
	laptopVersion, got := a.sync(laptop, 0)
	a.expect(got, models.Progress{EpisodeID: first, Position: 100})

	// Only what's new comes back.
	a.sync(laptop, laptopVersion, listened(second, 5, 0),
		gin.H{"episode_id": first, "position": 0, "played": true, "age_ms": 0})
	phoneVersion, got = a.sync(phone, phoneVersion)
	a.expect(got, models.Progress{EpisodeID: first, Played: true}, models.Progress{EpisodeID: second, Position: 5})
	_, got = a.sync(phone, phoneVersion)
	a.expect(got)

	// A version from the future means the server lost data, so everything comes back.
	if _, got = a.sync(phone, phoneVersion+100); len(got) != 2 {
		t.Errorf("got %v after a restore, want both", got)
	}
}

func TestLatestListeningWins(t *testing.T) {
	a := newApp(t, nil)
	phone := a.signUp(models.LinkSetup, "scott")
	laptop := a.signIn("scott", password, 200)
	id := a.episodeIDs(phone, 1)[0]

	version, _ := a.sync(laptop, 0, listened(id, 500, 60_000))
	// The phone was offline and listened an hour ago. It gets the newer progress
	// back even though it's already up to date with that version.
	version, got := a.sync(phone, version, listened(id, 100, 3_600_000))
	a.expect(got, models.Progress{EpisodeID: id, Position: 500})
	_, got = a.sync(laptop, version)
	a.expect(got)

	// It listened offline again, but after the laptop did.
	a.sync(phone, version, listened(id, 200, 30_000))
	_, got = a.sync(laptop, version)
	a.expect(got, models.Progress{EpisodeID: id, Position: 200})
}

func TestProgressRemembersTheDuration(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	id := a.episodeIDs(token, 1)[0]
	change := listened(id, 100, 0)
	change["duration"] = 3621
	a.sync(token, 0, change)
	version, got := a.sync(token, 0, listened(id, 200, 0)) // Without one, such as from an older app.
	a.expect(got, models.Progress{EpisodeID: id, Position: 200, Duration: 3621})
	change["duration"] = 3703
	_, got = a.sync(token, version, change)
	a.expect(got, models.Progress{EpisodeID: id, Position: 100, Duration: 3703})
	change["duration"] = -1
	a.request("POST", "/progress/sync", token, gin.H{"changes": []gin.H{change}}, 422)
}

func TestProgressIsPrivate(t *testing.T) {
	a := newApp(t, nil)
	scott := a.signUp(models.LinkSetup, "scott")
	friend := a.signUp(models.LinkInvite, "friend")
	id := a.episodeIDs(scott, 1)[0]

	a.sync(scott, 0, listened(id, 100, 0))
	_, got := a.sync(friend, 0)
	a.expect(got)
	a.sync(friend, 0, listened(id, 7, 0))
	_, got = a.sync(scott, 0)
	a.expect(got, models.Progress{EpisodeID: id, Position: 100})
	a.request("POST", "/progress/sync", "", gin.H{"since": 0}, 401)
}

func TestProgressValidation(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	id := a.episodeIDs(token, 1)[0]

	// A deleted episode shouldn't stop the rest from syncing.
	_, got := a.sync(token, 0, listened("missing", 5, 0), listened(id, 9, 0))
	a.expect(got, models.Progress{EpisodeID: id, Position: 9})

	a.request("POST", "/progress/sync", token, gin.H{"changes": []gin.H{listened(id, -1, 0)}}, 422)
	a.request("POST", "/progress/sync", token, gin.H{"changes": []gin.H{listened(id, 1, -1)}}, 422)

	// A full request has to fit within the body limit.
	changes := make([]gin.H, 201)
	for i := range changes {
		changes[i] = listened(strings.Repeat("x", 36), 10_000_000, 315_360_000_000)
	}
	a.request("POST", "/progress/sync", token, gin.H{"changes": changes}, 422)
	a.request("POST", "/progress/sync", token, gin.H{"changes": changes[:200]}, 200)
}

func TestSyncingAtOnceKeepsEveryChange(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 12)

	var wg sync.WaitGroup
	var mu sync.Mutex
	versions := map[int64]bool{}
	for i, id := range ids {
		wg.Go(func() {
			version, _ := a.sync(token, 0, listened(id, i+1, 0))
			mu.Lock()
			defer mu.Unlock()
			versions[version] = true
		})
	}
	wg.Wait()
	if len(versions) != len(ids) {
		t.Errorf("got %d versions for %d syncs", len(versions), len(ids))
	}
	if _, got := a.sync(token, 0); len(got) != len(ids) {
		t.Errorf("got %d changes, want %d", len(got), len(ids))
	}
}
