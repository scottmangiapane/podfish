package library

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"podfish/api/archive"
	"podfish/api/covers"
	"podfish/api/database"
	"podfish/api/internal/testdb"
	"podfish/api/models"
)

const audio = "ID3 some audio"

type fixture struct {
	*testing.T
	*Library
	respond http.HandlerFunc
	server  *httptest.Server
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{T: t, respond: func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, audio) }}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.respond(w, r) }))
	t.Cleanup(f.server.Close)
	db := testdb.Open(t)
	store, err := covers.NewStore(db, filepath.Join(t.TempDir(), "covers"), f.server.Client())
	f.must(err)
	f.Library = New(db, filepath.Join(t.TempDir(), "podcasts"), f.server.Client(), store)
	f.minFree = 0
	now := database.Now()
	f.create(&models.Podcast{PodcastID: "show", RSS: "https://example.com/rss", Title: "Show", SaveMode: models.SaveOff, NextSyncAt: now, CreatedAt: now})
	return f
}

func (f *fixture) create(value any) {
	f.Helper()
	if err := f.db.Create(value).Error; err != nil {
		f.Fatal(err)
	}
}

func (f *fixture) addEpisode(id, title string, published time.Time) {
	f.Helper()
	f.create(&models.Episode{EpisodeID: id, PodcastID: "show", GUID: id, Title: title, PublishedAt: published,
		AudioURL: f.server.URL + "/" + id, InFeed: true, CreatedAt: database.Now()})
}

// work downloads everything that's due, one at a time.
func (f *fixture) work() {
	f.Helper()
	f.must(f.addAutomatic())
	for range 20 {
		if f.Check() != nil {
			return
		}
		job, err := f.next()
		f.must(err)
		if job == nil {
			f.updateChangedDetails(context.Background())
			return
		}
		f.save(context.Background(), job)
		f.release(job.EpisodeID)
	}
	f.Fatal("it never finishes")
}

func (f *fixture) must(err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}

func (f *fixture) get(id string) (saved models.SavedEpisode) {
	f.Helper()
	if err := f.db.First(&saved, "episode_id = ?", id).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		f.Fatal(err)
	}
	return saved
}

func (f *fixture) files() (names []string) {
	filepath.WalkDir(f.dir, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() != marker && entry.Name() != archive.FileName {
			name, _ := filepath.Rel(f.dir, path)
			names = append(names, name)
		}
		return nil
	})
	return names
}

func (f *fixture) wantFiles(want ...string) {
	f.Helper()
	if got := f.files(); !slices.Equal(got, want) {
		f.Errorf("got files %q, want %q", got, want)
	}
}

var day = time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

func TestSaveModes(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("old", "Old", day)
	f.work()
	f.wantFiles()

	f.must(f.SetMode("show", models.SaveNew))
	f.addEpisode("again", "Added again", database.Now().AddDate(-1, 0, 0))
	f.addEpisode("new", "New", database.Now())
	f.work()
	if f.get("old").Path != "" || f.get("again").Path != "" || f.get("new").Path == "" {
		t.Errorf("only the new one should be saved: %q", f.files())
	}

	f.must(f.SetMode("show", models.SaveAll))
	f.must(f.addAutomatic())
	f.must(f.SetMode("show", models.SaveOff)) // Cancels those that haven't started.
	f.work()
	if len(f.files()) != 1 {
		t.Errorf("turning it off should keep what's there and stop: %q", f.files())
	}

	f.must(f.SetMode("show", models.SaveAll))
	f.work()
	if len(f.files()) != 3 {
		t.Errorf("everything should be saved: %q", f.files())
	}
	f.must(f.Remove("old"))
	f.work()
	if len(f.files()) != 2 {
		t.Errorf("a deleted one came back: %q", f.files())
	}
	f.must(f.SetMode("show", models.SaveAll)) // Already chosen, so nothing changes.
	f.work()
	if len(f.files()) != 2 {
		t.Errorf("a deleted one came back: %q", f.files())
	}
	f.must(f.SetMode("show", models.SaveNew))
	f.work()
	if len(f.files()) != 2 {
		t.Errorf("saving new ones brought back a deleted one: %q", f.files())
	}
	f.must(f.SetMode("show", models.SaveAll))
	f.work()
	if len(f.files()) != 3 {
		t.Errorf("choosing to save all again should include deleted ones: %q", f.files())
	}
	f.must(f.RemovePodcast("show"))
	f.work()
	f.wantFiles()
	if _, err := os.Stat(filepath.Join(f.dir, "Show [show]")); !errors.Is(err, os.ErrNotExist) {
		t.Error("an empty folder was left behind")
	}
}

func TestSavingAgainKeepsTheOldFileUntilItWorks(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	f.must(f.Request("a"))
	f.work()
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
	content := func() string {
		file, err := f.Open(f.get("a"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		bytes, _ := os.ReadFile(file.Name())
		return string(bytes)
	}

	for name, respond := range map[string]http.HandlerFunc{
		"error page": func(w http.ResponseWriter, r *http.Request) { http.Error(w, audio, 404) },
		"web page":   func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<html>Sign in</html>") },
		"empty":      func(w http.ResponseWriter, r *http.Request) {},
		"interrupted": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "9999")
			fmt.Fprint(w, audio)
		},
		"too large": func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Length", "9999999999") },
	} {
		f.respond = respond
		f.must(f.Request("a"))
		f.work()
		saved := f.get("a")
		if saved.Error == "" || saved.NextAttemptAt == nil || content() != audio {
			t.Errorf("%s: got %+v", name, saved)
		}
		f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
	}

	f.respond = func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ID3 fixed") }
	f.must(f.Request("a"))
	f.work()
	if saved := f.get("a"); saved.Error != "" || saved.NextAttemptAt != nil || content() != "ID3 fixed" {
		t.Errorf("got %+v", saved)
	}
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
}

func TestGivesUpUntilRetried(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	working := f.respond
	f.respond = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }
	f.must(f.Request("a"))
	for range maxAttempts {
		if f.get("a").NextAttemptAt == nil {
			t.Fatal("gave up too early")
		}
		f.db.Model(&models.SavedEpisode{}).Where("next_attempt_at IS NOT NULL").Update("next_attempt_at", database.Now())
		f.work()
	}
	if saved := f.get("a"); saved.NextAttemptAt != nil || saved.Error == "" {
		t.Errorf("got %+v, want it to give up", saved)
	}
	f.respond = working
	f.must(f.Retry("show"))
	f.work()
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
}

func TestCancelingWhileDownloading(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	f.respond = func(w http.ResponseWriter, r *http.Request) {
		if err := f.Remove("a"); err != nil {
			t.Error(err)
		}
		fmt.Fprint(w, audio)
	}
	f.must(f.Request("a"))
	f.work()
	f.wantFiles()
	if saved := f.get("a"); saved.Path != "" {
		t.Errorf("got %+v", saved)
	}
}

func TestShuttingDownKeepsFinishedDownloads(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	f.must(f.Request("a"))
	if problem := f.Check(); problem != nil {
		t.Fatal(problem)
	}
	job, err := f.next()
	f.must(err)
	ctx, cancel := context.WithCancel(context.Background())
	f.client.Transport = finished{f.client.Transport, cancel}
	f.save(ctx, job)
	if ctx.Err() == nil {
		t.Fatal("it should have been canceled")
	}
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
	if saved := f.get("a"); saved.Path == "" || saved.NextAttemptAt != nil {
		t.Errorf("got %+v", saved)
	}
}

// finished calls a function once a response has been read to the end.
type finished struct {
	http.RoundTripper
	call func()
}

func (f finished) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := f.RoundTripper.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(res.Body)
	res.Body = io.NopCloser(io.MultiReader(bytes.NewReader(data), endReader(f.call)))
	return res, err
}

type endReader func()

func (r endReader) Read([]byte) (int, error) {
	r()
	return 0, io.EOF
}

func TestHarmfulTitlesStayInTheFolder(t *testing.T) {
	f := newFixture(t)
	f.db.Model(&models.Podcast{}).Where("podcast_id = 'show'").Update("title", "../../..")
	outside := filepath.Join(filepath.Dir(f.dir), "app.db")
	f.must(os.WriteFile(outside, []byte("safe"), 0o600))
	for i, title := range []string{"../../app.db", "/etc/passwd", "..", "", "CON\x00\n<b>", "same", "same", strings.Repeat("é", 500)} {
		id := fmt.Sprint(i)
		f.addEpisode(id, title, day)
		f.must(f.Request(id))
	}
	f.work()
	if files := f.files(); len(files) != 8 {
		t.Errorf("got %q", files)
	}
	for _, name := range f.files() {
		if strings.Count(name, "/") != 1 || len(name) > 200 {
			t.Errorf("unsafe name: %q", name)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(f.dir))
	if content, _ := os.ReadFile(outside); string(content) != "safe" || len(entries) != 2 {
		t.Error("something was written outside of the folder")
	}
}

func TestLinksCannotLeadOutside(t *testing.T) {
	f := newFixture(t)
	f.must(os.MkdirAll(f.dir, 0o755))
	outside := t.TempDir()
	f.must(os.Symlink(outside, filepath.Join(f.dir, "Show [show]")))
	f.addEpisode("a", "One", day)
	f.must(f.Request("a"))
	f.work()
	if entries, _ := os.ReadDir(outside); len(entries) > 0 || f.get("a").Path != "" {
		t.Error("it followed a link out of the folder")
	}
}

func TestProblemsPauseSaving(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	f.addEpisode("b", "Two", day)
	f.must(f.Request("a"))
	f.minFree = 1 << 62
	if f.CheckSpace(1) == nil {
		t.Error("imports shouldn't use the space that's kept free")
	}
	f.work()
	if f.Check() != errFull || f.get("a").Attempts != 0 {
		t.Errorf("got %v", f.Check())
	}
	f.minFree = 0
	f.work()
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")

	// The drive is disconnected, which leaves an empty folder.
	f.must(os.Rename(f.dir, f.dir+"-drive"))
	f.must(os.Mkdir(f.dir, 0o755))
	f.must(f.Request("b"))
	f.work()
	if f.Check() != errMissing || len(f.files()) != 0 {
		t.Errorf("got %v and %q, want it to wait for the drive", f.Check(), f.files())
	}
	if _, err := f.Open(f.get("a")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("got %v", err)
	}
	f.must(os.Remove(f.dir))
	f.must(os.Rename(f.dir+"-drive", f.dir))
	f.work()
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3", "Show [show]/2026-12-26 Two [b].mp3")

	f.must(os.Remove(filepath.Join(f.dir, marker))) // Moved to another folder, without the hidden file.
	if problem := f.Check(); problem != nil {
		t.Errorf("got %v", problem)
	}

	if os.Getuid() != 0 { // Root can write anywhere.
		f.must(os.Remove(filepath.Join(f.dir, marker)))
		f.must(os.Chmod(f.dir, 0o555))
		defer os.Chmod(f.dir, 0o755)
		if problem := f.Check(); problem == nil {
			t.Error("a read-only folder wasn't noticed")
		}
	}
}

func TestRun(t *testing.T) {
	f := newFixture(t)
	f.must(os.MkdirAll(f.dir, 0o755))
	f.must(os.WriteFile(filepath.Join(f.dir, marker+"-crashed"+partialSuffix), nil, 0o600))
	for i := range 6 {
		f.addEpisode(fmt.Sprint(i), "Episode", day)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.Library.Run(ctx); close(done) }()
	f.must(f.SetMode("show", models.SaveAll))
	deadline := time.Now().Add(5 * time.Second)
	for {
		var count int64
		f.db.Model(&models.SavedEpisode{}).Where("path <> ''").Count(&count)
		if count == 6 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d were saved", count)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if files := f.files(); len(files) != 6 {
		t.Errorf("got %q", files)
	}
}

func TestDetectAudio(t *testing.T) {
	for _, test := range []struct{ start, claimed, want string }{
		{"ID3\x04", "text/html", "audio/mpeg"},
		{"\xFF\xFB\x90", "", "audio/mpeg"},
		{"\xFF\xF1\x50", "audio/mpeg", "audio/aac"},
		{"\x00\x00\x00\x20ftypM4A ", "", "audio/mp4"},
		{"OggS", "", "audio/ogg"},
		{"\x00\x00\x00\x00", "audio/mpeg", "audio/mpeg"},
		{"\x00\x00\x00\x00", "application/octet-stream", ""},
		{"<!DOCTYPE html><script>", "audio/mpeg", ""},
		{"<svg xmlns=", "audio/mpeg", ""},
		{"Not found", "audio/mpeg", ""},
		{"", "audio/mpeg", ""},
	} {
		if got, _ := detectAudio([]byte(test.start), test.claimed); got != test.want {
			t.Errorf("%q as %q: got %q, want %q", test.start, test.claimed, got, test.want)
		}
	}
}
