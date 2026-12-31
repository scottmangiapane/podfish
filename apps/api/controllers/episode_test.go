package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/database"
	"podfish/api/models"
)

func TestEpisodePaging(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	_, podcast := a.request("POST", "/subscriptions", token, gin.H{"rss": feedServer(t, 11).URL}, 201)
	if podcast["episode_count"] != 11.0 {
		t.Errorf("got a count of %v, want 11", podcast["episode_count"])
	}
	for _, sort := range []string{"asc", "desc"} {
		var all []models.Episode
		cursor := ""
		for range 10 {
			res, _ := a.request("GET", "/episodes?limit=3&sort="+sort+"&cursor="+cursor, token, nil, 200)
			var page []models.Episode
			json.Unmarshal(res.Body.Bytes(), &page)
			if len(page) == 0 {
				break
			}
			all = append(all, page...)
			cursor = page[len(page)-1].EpisodeID
		}
		seen := map[string]bool{}
		for i, episode := range all {
			seen[episode.EpisodeID] = true
			if i > 0 && all[i-1].PublishedAt.Compare(episode.PublishedAt) == map[string]int{"asc": 1, "desc": -1}[sort] {
				t.Errorf("%s: out of order at %d", sort, i)
			}
		}
		if len(all) != 11 || len(seen) != 11 {
			t.Errorf("%s: got %d episodes, %d unique, want 11", sort, len(all), len(seen))
		}
	}
	a.request("GET", "/episodes?limit=9999", token, nil, 422)
}

func TestSearch(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkInvite, "scott")
	titles := []string{"Beyoncé, Part 1", "Beyoncé, Part 2", "ÉLAN: 100% true", "Something else"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Show</title>`)
		for i, title := range titles {
			fmt.Fprintf(w, `<item><title>%s</title><guid>%d</guid><pubDate>Tue, %02d Dec 2026 10:00:00 GMT</pubDate>`+
				`<enclosure url="https://example.com/%d.mp3"/></item>`, title, i, i+1, i)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	defer server.Close()
	a.request("POST", "/subscriptions", token, gin.H{"rss": server.URL}, 201)
	find := func(token, query string) (found []listedEpisode) {
		t.Helper()
		res, _ := a.request("GET", "/episodes?"+query, token, nil, 200)
		json.Unmarshal(res.Body.Bytes(), &found)
		return found
	}
	for search, want := range map[string][]string{
		"beyonce":      {titles[1], titles[0]},
		"2%20BEYONCE":  {titles[1]},
		"beyonce%20x":  {},
		"%C3%A9lan":    {titles[2]},
		"100%25":       {titles[2]},
		"_":            {}, // Isn't a wildcard.
		"%20":          {titles[3], titles[2], titles[1], titles[0]},
		"'%20OR%201=1": {},
	} {
		got := []string{}
		for _, episode := range find(token, "search="+search) {
			got = append(got, episode.Title)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", search, got, want)
		}
	}
	first := find(token, "search=part&limit=1")
	if len(first) != 1 || first[0].PodcastTitle != "Show" {
		t.Fatalf("got %+v", first)
	}
	second := find(token, "search=part&limit=1&cursor="+first[0].EpisodeID)
	if len(second) != 1 || second[0].Title != titles[0] {
		t.Errorf("got %+v on the next page", second)
	}
	if found := find(a.signUp(models.LinkInvite, "stranger"), "search=beyonce"); len(found) != 0 {
		t.Errorf("a stranger found %+v", found)
	}
}

func TestNewAndInProgressEpisodes(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 5)
	for i, id := range ids {
		age := time.Duration(i) * time.Hour
		if i == 4 {
			age = 15 * 24 * time.Hour
		}
		a.db.Model(&models.Episode{}).Where("episode_id = ?", id).Update("published_at", database.Now().Add(-age))
	}
	a.expectIDs(a.list(token, "/episodes/new"), ids[0], ids[1], ids[2], ids[3])
	a.expectIDs(a.list(token, "/episodes/in-progress"))

	played := gin.H{"episode_id": ids[2], "position": 0, "played": true, "age_ms": 0}
	unplayed := gin.H{"episode_id": ids[3], "position": 0, "played": false, "age_ms": 0}
	a.sync(token, 0, listened(ids[0], 10, 60_000), listened(ids[1], 20, 0), played, unplayed)
	a.expectIDs(a.list(token, "/episodes/new"), ids[3])
	a.expectIDs(a.list(token, "/episodes/in-progress"), ids[1], ids[0])

	var episode models.Episode
	a.db.First(&episode)
	path := "/subscriptions/" + episode.PodcastID
	_, podcast := a.request("PUT", path, token, gin.H{"hide_new": true}, 200)
	if podcast["hide_new"] != true {
		t.Errorf("got %v, want it hidden", podcast)
	}
	a.expectIDs(a.list(token, "/episodes/new"))
	a.expectIDs(a.list(token, "/episodes/in-progress"), ids[1], ids[0])
	a.request("PUT", path, token, gin.H{}, 422)
	a.request("PUT", path, token, gin.H{"hide_new": false}, 200)
	a.expectIDs(a.list(token, "/episodes/new"), ids[3])
}

func TestNextEpisodes(t *testing.T) {
	a := newApp(t, nil)
	token := a.signUp(models.LinkSetup, "scott")
	ids := a.episodeIDs(token, 6) // newest first
	next := func(id string) []string { return a.list(token, "/episodes/"+id+"/next") }

	a.expectIDs(next(ids[3]), ids[2], ids[1], ids[0], ids[4], ids[5])
	a.expectIDs(next(ids[0]), ids[1], ids[2], ids[3], ids[4], ids[5])

	// Finished ones are skipped, but not those that were only started.
	a.sync(token, 0, gin.H{"episode_id": ids[2], "position": 0, "played": true, "age_ms": 0}, listened(ids[1], 100, 0))
	a.expectIDs(next(ids[3]), ids[1], ids[0], ids[4], ids[5])

	// Removed ones may not play anymore.
	a.db.Exec("UPDATE episodes SET in_feed = FALSE WHERE episode_id = ?", ids[4])
	a.expectIDs(next(ids[3]), ids[1], ids[0], ids[5])

	other := a.signUp(models.LinkInvite, "other")
	a.request("GET", "/episodes/"+ids[0]+"/next", other, nil, 404)
}
