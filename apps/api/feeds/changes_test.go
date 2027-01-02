package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/httpclient"
	"podfish/api/internal/testdb"
	"podfish/api/models"
)

const someDate = "Tue, 01 Dec 2026 10:00:00 GMT"

type feedItem struct{ title, guid, date, audio string }

func feedOf(items ...feedItem) string {
	var feed strings.Builder
	feed.WriteString(`<rss version="2.0"><channel><title>Show</title>`)
	for _, item := range items {
		fmt.Fprintf(&feed, `<item><title>%s</title><guid>%s</guid><pubDate>%s</pubDate><enclosure url="https://example.com/%s"/></item>`,
			item.title, item.guid, item.date, item.audio)
	}
	return feed.String() + `</channel></rss>`
}

// syncTwice returns the episodes from before and after a feed changes, by title.
func syncTwice(t *testing.T, first, second string) (before, after map[string]models.Episode) {
	db := testdb.Open(t)
	body := first
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer server.Close()
	service := NewService(db, time.Hour, httpclient.New(loopback))
	podcast, err := service.Add(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	before = episodesByGUID(db)
	body = second
	if err := service.Sync(context.Background(), podcast); err != nil {
		t.Fatal(err)
	}
	return before, episodesByGUID(db)
}

func episodesByGUID(db *gorm.DB) map[string]models.Episode {
	var episodes []models.Episode
	db.Find(&episodes)
	found := map[string]models.Episode{}
	for _, episode := range episodes {
		found[episode.GUID] = episode
	}
	return found
}

func TestEpisodesSurviveNewGUIDs(t *testing.T) {
	before, after := syncTwice(t,
		feedOf(feedItem{"One", "a1", someDate, "1.mp3"}, feedItem{"Two", "a2", someDate, "2.mp3"}),
		// One has a new title and the other a new address.
		feedOf(feedItem{"One (updated)", "b1", someDate, "1.mp3"}, feedItem{"Two", "b2", someDate, "moved/2.mp3"}))
	if len(after) != 2 || after["b1"].EpisodeID != before["a1"].EpisodeID || after["b2"].EpisodeID != before["a2"].EpisodeID {
		t.Errorf("got %+v, want the same episodes as %+v", after, before)
	}
	if !after["b1"].InFeed || after["b1"].Title != "One (updated)" {
		t.Errorf("got %+v, want it updated", after["b1"])
	}
}

func TestDifferentEpisodesStaySeparate(t *testing.T) {
	const later = "Wed, 02 Dec 2026 10:00:00 GMT"
	for name, feeds := range map[string][2]string{
		"news that reuses its title and address": {
			feedOf(feedItem{"News", "a", someDate, "latest.mp3"}),
			feedOf(feedItem{"News", "b", later, "latest.mp3"}),
		},
		"both are still in the feed": {
			feedOf(feedItem{"Same", "a", someDate, "1.mp3"}),
			feedOf(feedItem{"Same", "b", someDate, "1.mp3"}, feedItem{"Same", "a", someDate, "1.mp3"}),
		},
		"undated": {
			feedOf(feedItem{"News", "a", "", "latest.mp3"}),
			feedOf(feedItem{"News", "b", "", "latest.mp3"}),
		},
	} {
		before, after := syncTwice(t, feeds[0], feeds[1])
		if len(after) != 2 || after["a"].EpisodeID != before["a"].EpisodeID {
			t.Errorf("%s: got %+v, want two episodes", name, after)
		}
	}
	// It isn't clear which of these is which.
	_, after := syncTwice(t,
		feedOf(feedItem{"Same", "a1", someDate, "1.mp3"}, feedItem{"Same", "a2", someDate, "2.mp3"}),
		feedOf(feedItem{"Same", "b1", someDate, "3.mp3"}))
	if len(after) != 3 {
		t.Errorf("got %d episodes, want 3", len(after))
	}
}

func TestDates(t *testing.T) {
	want := time.Date(2025, 11, 4, 10, 25, 41, 0, time.UTC)
	for _, date := range []string{"Tue, 04 Nov 2025 10:25:41 GMT", "Tues, 04 Nov 2025 10:25:41 +0000", "周二, 4 Nov 2025 11:25:41 +0100"} {
		feed, err := parse([]byte(feedOf(feedItem{"One", "a", date, "1.mp3"})))
		if err != nil || !feed.episodes[0].PublishedAt.Equal(want) {
			t.Errorf("%s: got %v, %v", date, feed.episodes[0].PublishedAt, err)
		}
	}
}

func TestUndatedEpisodes(t *testing.T) {
	latest, older := feedItem{"Latest", "b", "soon", "2.mp3"}, feedItem{"Older", "a", "", "1.mp3"}
	before, after := syncTwice(t, feedOf(latest, older), feedOf(feedItem{"New", "c", "", "3.mp3"}, latest, older))
	if before["b"].PublishedAt.Year() != 1970 || !before["b"].PublishedAt.After(before["a"].PublishedAt) {
		t.Errorf("got %+v, want unknown dates in the order of the feed", before)
	}
	if time.Since(after["c"].PublishedAt) > time.Minute || !after["b"].PublishedAt.Equal(before["b"].PublishedAt) {
		t.Errorf("got %+v, want only the new one to be from today", after)
	}
}

func TestOnlyVideo(t *testing.T) {
	video := `<item><title>V</title><guid>v</guid><enclosure url="https://example.com/v.mp4" type="video/mp4"/></item></channel>`
	if _, err := parse([]byte(strings.Replace(feedOf(), "</channel>", video, 1))); !errors.Is(err, errOnlyVideo) {
		t.Errorf("got %v, want an explanation", err)
	}
	mixed := strings.Replace(feedOf(feedItem{"One", "a", someDate, "1.mp3"}), "</channel>", video, 1)
	if feed, err := parse([]byte(mixed)); err != nil || len(feed.episodes) != 1 {
		t.Errorf("got %+v, %v, want the audio", feed, err)
	}
	if _, err := parse([]byte(feedOf())); err != nil {
		t.Errorf("got %v, but new podcasts can be empty", err)
	}
}

func TestMovedFeeds(t *testing.T) {
	db := testdb.Open(t)
	status, target := http.StatusMovedPermanently, "/new"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" || r.URL.Path == "/older" {
			http.Redirect(w, r, target, status)
			return
		}
		fmt.Fprint(w, feedOf(feedItem{"One", "a", someDate, "1.mp3"}))
	}))
	defer server.Close()
	service := NewService(db, time.Hour, httpclient.New(loopback))
	podcast, err := service.Add(context.Background(), server.URL+"/old")
	if err != nil {
		t.Fatal(err)
	}
	// syncAfter pretends that the redirect has been the same for this long.
	syncAfter := func(age time.Duration) string {
		t.Helper()
		db.Model(podcast).Update("moved_since", database.Now().Add(-age))
		db.First(podcast, "podcast_id = ?", podcast.PodcastID)
		if err := service.Sync(context.Background(), podcast); err != nil {
			t.Fatal(err)
		}
		var saved models.Podcast
		db.First(&saved, "podcast_id = ?", podcast.PodcastID)
		return strings.TrimPrefix(saved.RSS, server.URL)
	}

	if got := syncAfter(6 * 24 * time.Hour); got != "/old" {
		t.Errorf("moved to %s too early", got)
	}
	target = "/temporary?token=1"
	if got := syncAfter(8 * 24 * time.Hour); got != "/old" {
		t.Errorf("moved to %s, which had just changed", got)
	}
	target, status = "/new", http.StatusFound
	syncAfter(0)
	if got := syncAfter(8 * 24 * time.Hour); got != "/old" {
		t.Errorf("moved to %s, which was only temporary", got)
	}
	status = http.StatusMovedPermanently
	syncAfter(0)
	if got := syncAfter(8 * 24 * time.Hour); got != "/new" {
		t.Errorf("still at %s", got)
	}

	// Every address leads to the same podcast, including one that wasn't known before.
	for _, path := range []string{"/old", "/new", "/older"} {
		if found, err := service.Add(context.Background(), server.URL+path); err != nil || found.PodcastID != podcast.PodcastID {
			t.Errorf("adding %s: got %+v, %v", path, found, err)
		}
		if found, err := service.AddLater(server.URL+path, ""); err != nil || found.PodcastID != podcast.PodcastID {
			t.Errorf("importing %s: got %+v, %v", path, found, err)
		}
	}
}

func TestMovesThatLoseSomethingAreIgnored(t *testing.T) {
	for _, urls := range [][2]string{{"https://a.example/", "http://b.example/"}, {"https://me:secret@a.example/", "https://b.example/"}} {
		from, _ := http.NewRequest("GET", urls[0], nil)
		to, _ := http.NewRequest("GET", urls[1], nil)
		if isSafeMove(from.URL, to.URL) {
			t.Errorf("moved from %s to %s", urls[0], urls[1])
		}
	}
}

func TestStoppedFeeds(t *testing.T) {
	db := testdb.Open(t)
	title := "Before"
	var during func()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if during != nil {
			during()
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title></channel></rss>`, title)
	}))
	defer server.Close()
	service := NewService(db, time.Hour, httpclient.New(loopback))
	podcast, err := service.Add(t.Context(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	db.Model(podcast).Updates(map[string]any{"save_mode": models.SaveNew, "next_sync_at": database.Now()})

	// Stopping it while it's being checked keeps what we have.
	title = "Subscription ended"
	during = func() { service.SetCheck(podcast.PodcastID, false) }
	if err := service.Sync(t.Context(), podcast); err != nil {
		t.Fatal(err)
	}
	var saved models.Podcast
	db.First(&saved)
	if saved.Title != "Before" || saved.CheckFeed {
		t.Errorf("got %+v", saved)
	}
	db.Model(&saved).Update("next_sync_at", database.Now())
	if due, err := service.ClaimDue(5); err != nil || len(due) != 0 {
		t.Errorf("got %v, %v, want nothing to check", due, err)
	}
	during = nil
	if result := service.SetCheck(podcast.PodcastID, true); result.Error != nil || result.RowsAffected != 1 {
		t.Error(result.Error)
	}
	if due, _ := service.ClaimDue(5); len(due) != 1 {
		t.Errorf("got %v, want it to be checked again", due)
	}
	db.Model(&saved).Updates(map[string]any{"rss": "", "check_feed": false})
	if result := service.SetCheck(podcast.PodcastID, true); result.RowsAffected != 0 {
		t.Error("there's no address to check")
	}
}

func TestImportedEpisodesReturnToTheFeed(t *testing.T) {
	db := testdb.Open(t)
	body := feedOf()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer server.Close()
	service := NewService(db, time.Hour, httpclient.New(loopback))
	podcast, err := service.Add(t.Context(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for id, title := range map[string]string{"one": "1_ One", "twice": "Twice", "other": "Other"} {
		db.Create(&models.Episode{EpisodeID: id, PodcastID: podcast.PodcastID, GUID: models.UnknownGUID + id, Title: title, PublishedAt: day})
	}
	body = feedOf(feedItem{"1: One", "a", someDate, "1.mp3"}, feedItem{"Twice", "b", someDate, "2.mp3"},
		feedItem{"Twice", "c", "Tue, 01 Dec 2026 20:00:00 GMT", "3.mp3"}, feedItem{"Other", "d", "Sat, 05 Dec 2026 10:00:00 GMT", "4.mp3"})
	if err := service.Sync(t.Context(), podcast); err != nil {
		t.Fatal(err)
	}
	episodes := episodesByGUID(db)
	if len(episodes) != 6 || episodes["a"].EpisodeID != "one" || !episodes["a"].InFeed {
		t.Errorf("got %+v", episodes)
	}
	if episodes["b"].EpisodeID == "twice" || episodes["c"].EpisodeID == "twice" || episodes["d"].EpisodeID == "other" {
		t.Error("unclear matches should stay separate")
	}
}
