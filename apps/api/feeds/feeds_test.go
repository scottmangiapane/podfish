package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"podfish/api/database"
	"podfish/api/internal/testdb"
	"podfish/api/models"
)

var loopback = netip.MustParsePrefix("127.0.0.0/8")

const sampleFeed = `<?xml version="1.0"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel>
<title>Tom &amp; Co</title><itunes:author>Tom</itunes:author>
<description>Hi &lt;script&gt;alert(1)&lt;/script&gt;&lt;b&gt;there&lt;/b&gt;</description>
<itunes:image href="https://example.com/cover.jpg"/>
<item><title>One</title><guid>1</guid><pubDate>Tue, 01 Dec 2026 10:00:00 GMT</pubDate>
<itunes:duration>01:00:05</itunes:duration><enclosure url="https://example.com/1.mp3" type="audio/mpeg"/></item>
<item><title>Undated</title><guid>2</guid><enclosure url="https://example.com/2.mp3" type="audio/mpeg"/></item>
<item><title>Duplicate</title><guid>1</guid><enclosure url="https://example.com/3.mp3" type="audio/mpeg"/></item>
<item><title>No audio</title><guid>4</guid></item>
<item><title>Bad link</title><guid>5</guid><enclosure url="javascript:alert(1)" type="audio/mpeg"/></item>
</channel></rss>`

func TestIsPublic(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "172.17.0.2", "192.168.1.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "224.0.0.1", "::1", "::", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "2002:7f00:1::"} {
		if isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s should be blocked", ip)
		}
	}
	for _, ip := range []string{"1.1.1.1", "172.32.0.1", "2606:4700:4700::1111"} {
		if !isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s should be allowed", ip)
		}
	}
}

func TestFetchBlocksPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request reached a private server")
	}))
	defer server.Close()
	_, port, _ := strings.Cut(strings.TrimPrefix(server.URL, "http://"), ":")

	client := NewClient()
	for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "[::ffff:127.0.0.1]", "0.0.0.0"} {
		_, err := fetch(context.Background(), client, "http://"+host+":"+port, "", "")
		if !errors.Is(err, errBlocked) {
			t.Errorf("%s: got %v, want blocked", host, err)
		}
	}
}

func TestFetchOnlyReachesAllowedPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	for allowed, want := range map[string]error{"127.0.0.1/32": nil, "127.0.0.0/8": nil, "127.0.0.2/32": errBlocked, "192.168.0.0/16": errBlocked} {
		client := NewClient(netip.MustParsePrefix(allowed))
		if _, err := fetch(context.Background(), client, server.URL, "", ""); !errors.Is(err, want) {
			t.Errorf("allowing %s: got %v, want %v", allowed, err, want)
		}
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestFetchBlocksRedirectsToPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request reached a private server")
	}))
	defer server.Close()

	client := NewClient()
	transport := client.Transport
	client.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "public.example.com" {
			return transport.RoundTrip(req)
		}
		header := http.Header{"Location": {server.URL}}
		return &http.Response{StatusCode: http.StatusFound, Header: header, Body: http.NoBody, Request: req}, nil
	})
	if _, err := fetch(context.Background(), client, "https://public.example.com/feed", "", ""); !errors.Is(err, errBlocked) {
		t.Errorf("got %v, want blocked", err)
	}
}

func TestParse(t *testing.T) {
	feed, err := parse([]byte(sampleFeed))
	if err != nil {
		t.Fatal(err)
	}
	if feed.title != "Tom & Co" || feed.author != "Tom" || feed.imageURL != "https://example.com/cover.jpg" {
		t.Errorf("unexpected podcast: %+v", feed)
	}
	if strings.Contains(feed.description, "script") || !strings.Contains(feed.description, "<b>there</b>") {
		t.Errorf("unexpected description: %q", feed.description)
	}
	if len(feed.episodes) != 2 || feed.episodes[0].Title != "One" || feed.episodes[0].Duration != 3605 {
		t.Errorf("unexpected episodes: %+v", feed.episodes)
	}
	if _, err := parse([]byte("<html></html>")); !errors.Is(err, errNotAFeed) {
		t.Errorf("got %v, want not a feed", err)
	}
}

func TestParseOPML(t *testing.T) {
	feeds, err := ParseOPML(strings.NewReader(`<opml version="1.0"><body><outline text="Folder">
		<outline text="A &amp; B" xmlUrl="https://example.com/a"/></outline>
		<outline title="C" xmlUrl="https://example.com/c"/></body></opml>`))
	if err != nil || len(feeds) != 2 || feeds[0].Title != "A & B" || feeds[1].RSS != "https://example.com/c" {
		t.Errorf("got %+v, %v", feeds, err)
	}
	if _, err := ParseOPML(strings.NewReader("nope")); err == nil {
		t.Error("expected an error")
	}
}

func TestSyncUpdatesAndBacksOff(t *testing.T) {
	db := testdb.Open(t)
	body, status, conditional := sampleFeed, http.StatusOK, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` && status == http.StatusOK && body == sampleFeed {
			conditional++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	service := NewService(db, time.Hour, NewClient(loopback))
	podcast, err := service.Add(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	var before []models.Episode
	db.Order("guid").Find(&before)
	if len(before) != 2 {
		t.Fatalf("got %d episodes, want 2", len(before))
	}

	if err := service.Sync(context.Background(), podcast); err != nil || conditional != 1 {
		t.Errorf("expected a conditional request: %v", err)
	}

	body = strings.Replace(sampleFeed, "<title>One</title>", "<title>One (updated)</title>", 1)
	if err := service.Sync(context.Background(), podcast); err != nil {
		t.Fatal(err)
	}
	var after []models.Episode
	db.Order("guid").Find(&after)
	if len(after) != 2 || after[0].Title != "One (updated)" || after[0].EpisodeID != before[0].EpisodeID {
		t.Errorf("episode wasn't updated in place: %+v", after)
	}
	if !after[1].PublishedAt.Equal(before[1].PublishedAt) {
		t.Error("undated episode changed date")
	}

	status = http.StatusInternalServerError
	for range 3 {
		if err := service.Sync(context.Background(), podcast); err == nil {
			t.Fatal("expected an error")
		}
		db.First(podcast, "podcast_id = ?", podcast.PodcastID)
	}
	wait := time.Until(podcast.NextSyncAt)
	if podcast.LastSyncError != "Feed responded with HTTP 500" || wait < 3*time.Hour || wait > 5*time.Hour {
		t.Errorf("unexpected backoff: %v, %q", wait, podcast.LastSyncError)
	}
}

func TestRemovedEpisodesAreKept(t *testing.T) {
	db := testdb.Open(t)
	guids := []string{"a", "b"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Show</title>`)
		for _, guid := range guids {
			fmt.Fprintf(w, `<item><title>%s</title><guid>%s</guid><enclosure url="https://example.com/%s.mp3"/></item>`, guid, guid, guid)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	defer server.Close()
	service := NewService(db, time.Hour, NewClient(loopback))
	podcast, err := service.Add(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	// Changed by someone while the podcast is syncing.
	db.Model(&models.Podcast{}).Where("podcast_id = ?", podcast.PodcastID).Update("save_mode", models.SaveAll)

	for _, want := range [][]string{{"b"}, {"a", "b"}} {
		guids = want
		if err := service.Sync(context.Background(), podcast); err != nil {
			t.Fatal(err)
		}
		var listed []string
		var total int64
		db.Model(&models.Episode{}).Count(&total)
		db.Model(&models.Episode{}).Where("in_feed").Order("guid").Pluck("guid", &listed)
		if total != 2 || !slices.Equal(listed, want) {
			t.Errorf("got %d episodes with %v in the feed, want 2 with %v", total, listed, want)
		}
	}
	db.First(podcast, "podcast_id = ?", podcast.PodcastID)
	if podcast.SaveMode != models.SaveAll {
		t.Error("syncing undid a setting")
	}

	// Nobody follows it, but it's being saved.
	db.Model(podcast).Update("next_sync_at", database.Now())
	if claimed, err := service.ClaimDue(5); err != nil || len(claimed) != 1 {
		t.Errorf("it stopped syncing: %v", err)
	}
}

func TestWorkersNeverClaimTheSamePodcast(t *testing.T) {
	db := testdb.Open(t)
	const total = 40
	now := database.Now()
	db.Create(&models.User{UserID: "u", Username: "user", CreatedAt: now})
	service := NewService(db, time.Hour, NewClient(loopback))
	for i := range total {
		podcast, err := service.AddLater(fmt.Sprintf("https://example.com/%d", i), "")
		if err != nil {
			t.Fatal(err)
		}
		db.Create(&models.Subscription{UserID: "u", PodcastID: podcast.PodcastID, CreatedAt: now})
	}
	if _, err := service.AddLater("https://example.com/unsubscribed", uuid.NewString()); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	claims := map[string]int{}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			// A round can come up empty if other workers claimed the same batch.
			for range total {
				podcasts, err := service.ClaimDue(4)
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				for _, podcast := range podcasts {
					claims[podcast.PodcastID]++
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if len(claims) != total {
		t.Errorf("claimed %d podcasts, want %d", len(claims), total)
	}
	for id, count := range claims {
		if count != 1 {
			t.Errorf("podcast %s was claimed %d times", id, count)
		}
	}
}
