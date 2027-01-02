package importer

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"podfish/api/archive"
	"podfish/api/covers"
	"podfish/api/database"
	"podfish/api/feeds"
	"podfish/api/httpclient"
	"podfish/api/internal/testdb"
	"podfish/api/library"
	"podfish/api/models"
)

// The tests in commands cover whole imports. These are for the details.

type fixture struct {
	*testing.T
	*Importer
}

func newFixture(t *testing.T) *fixture {
	db := testdb.Open(t)
	client := httpclient.New(netip.MustParsePrefix("127.0.0.0/8"))
	store, err := covers.NewStore(db, t.TempDir(), client)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t, &Importer{
		Covers: store, DB: db, Feeds: feeds.NewService(db, time.Hour, client), Library: library.New(db, t.TempDir(), client, store),
	}}
}

func (f *fixture) create(value any) {
	f.Helper()
	if err := f.DB.Create(value).Error; err != nil {
		f.Fatal(err)
	}
}

func (f *fixture) plan(folder string) *Plan {
	f.Helper()
	plan, err := f.Plan(f.Context(), folder)
	if err != nil {
		f.Fatal(err)
	}
	return plan
}

// planned is for archives that should be fine.
func (f *fixture) planned(folder string) *Plan {
	f.Helper()
	plan := f.plan(folder)
	if len(plan.Problems) > 0 {
		f.Fatal(plan.Problems)
	}
	return plan
}

func (f *fixture) run(plan *Plan) (titles []string) {
	f.Helper()
	err := f.Import(f.Context(), plan, func(done int, title string) {
		if titles = append(titles, title); done != len(titles) {
			f.Errorf("it said that %d are done instead of %d", done, len(titles))
		}
	})
	if err != nil {
		f.Fatal(err)
	}
	return titles
}

func write(t *testing.T, folder, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// folderOf writes an archive. The audio is in files, by name.
func folderOf(t *testing.T, podcast archive.Podcast, files map[string]string, episodes ...archive.Episode) string {
	t.Helper()
	folder := t.TempDir()
	for name, content := range files {
		write(t, folder, name, content)
	}
	data, err := json.Marshal(archive.Archive{Version: archive.Version, Podcast: podcast, Episodes: episodes})
	if err != nil {
		t.Fatal(err)
	}
	write(t, folder, archive.FileName, string(data))
	return folder
}

func contains(messages []string, text string) bool {
	return slices.ContainsFunc(messages, func(message string) bool { return strings.Contains(message, text) })
}

func TestFindFolders(t *testing.T) {
	top := filepath.Join(t.TempDir(), `[old] shows*?`) // These mean something else in a search.
	for _, name := range []string{"a", "b", "empty"} {
		if err := os.MkdirAll(filepath.Join(top, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := FindFolders(top); err == nil {
		t.Error("expected an error without any archives")
	}
	a, b := filepath.Join(top, "a"), filepath.Join(top, "b")
	write(t, a, archive.FileName, "{}")
	write(t, b, archive.FileName, "{}")
	if found, err := FindFolders(top); err != nil || !slices.Equal(found, []string{a, b}) {
		t.Errorf("got %v, %v", found, err)
	}
	if found, err := FindFolders(a); err != nil || !slices.Equal(found, []string{a}) {
		t.Errorf("got %v, %v", found, err)
	}
	write(t, top, archive.FileName, "{}")
	if found, err := FindFolders(top); err != nil || !slices.Equal(found, []string{top}) {
		t.Errorf("an archive's own folders should be ignored: %v, %v", found, err)
	}
}

func TestMatch(t *testing.T) {
	day := time.Date(2015, 3, 4, 12, 0, 0, 0, time.UTC)
	known := []models.Episode{
		{GUID: "a", Title: "Start", PublishedAt: day},
		{GUID: "b", Title: "Middle", PublishedAt: day.AddDate(0, 0, 7)},
	}
	entry := func(guid, title string, date time.Time) Episode {
		published := date.Format(time.DateOnly)
		return Episode{Episode: archive.Episode{GUID: guid, Title: title, Published: &published}, publishedAt: date}
	}
	for name, test := range map[string]struct {
		entries []Episode
		want    []string // the GUIDs that they match, or nothing if they're new
		problem string
		note    string
	}{
		"same guid":                  {[]Episode{entry("a", "Start", day)}, []string{"a"}, "", ""},
		"same guid, different title": {[]Episode{entry("a", "Finale", day)}, []string{"a"}, "", "has the guid of"},
		"another guid":               {[]Episode{entry("x", "Start", day)}, []string{"a"}, "", ""},
		"another guid, but taken":    {[]Episode{entry("x", "Start", day), entry("a", "Start", day)}, []string{"", "a"}, "", ""},
		"no guid":                    {[]Episode{entry("", "Start", day)}, []string{"a"}, "", ""},
		"no guid, but taken":         {[]Episode{entry("", "Start", day), entry("a", "Start", day)}, []string{"", "a"}, "same episode as number 2", "from the same day as"},
		"no guid, twice":             {[]Episode{entry("", "Start", day), entry("", "Start", day)}, []string{"a", ""}, "same episode as number 1", "from the same day as"},
		"same title much later":      {[]Episode{entry("", "Start", day.AddDate(1, 0, 0))}, []string{""}, "", ""},
		"new on the same day":        {[]Episode{entry("a", "Start", day), entry("", "Bonus", day)}, []string{"a", ""}, "", "from the same day as"},
	} {
		plan := &Plan{Episodes: test.entries}
		plan.match(known)
		for i, episode := range plan.Episodes {
			got := ""
			if episode.Match != nil {
				got = episode.Match.GUID
			}
			if got != test.want[i] {
				t.Errorf("%s: episode %d matches %q, want %q", name, i+1, got, test.want[i])
			}
		}
		if test.problem == "" && len(plan.Problems) > 0 || !contains(plan.Problems, test.problem) && test.problem != "" {
			t.Errorf("%s: got problems %v", name, plan.Problems)
		}
		if test.note == "" && len(plan.Notes) > 0 || !contains(plan.Notes, test.note) && test.note != "" {
			t.Errorf("%s: got notes %v", name, plan.Notes)
		}
	}
}

func TestSameAudioIsOnlyImportedOnce(t *testing.T) {
	f := newFixture(t)
	show := archive.Podcast{Title: "Show"}
	files := map[string]string{"1.mp3": "ID3 one", "2.mp3": "ID3 two", "3.mp3": "ID3 one"} // All are the same size.
	plan := f.planned(folderOf(t, show, files,
		archive.Episode{File: "1.mp3", Title: "One"},
		archive.Episode{File: "2.mp3", Title: "Two"},
		archive.Episode{File: "3.mp3", Title: "One again"}))
	if plan.Episodes[0].Skip != "" || plan.Episodes[1].Skip != "" || plan.Episodes[2].Skip != `the same audio as "One"` {
		t.Errorf("got %+v", plan.Episodes)
	}
	if plan.size != int64(len("ID3 oneID3 two")) {
		t.Errorf("it needs %d bytes, which should leave out what's skipped", plan.size)
	}
	if titles := f.run(plan); !slices.Equal(titles, []string{"One", "Two"}) {
		t.Errorf("got %v", titles)
	}

	date := "2020-01-01"
	later := f.planned(folderOf(t, show, map[string]string{"x.mp3": "ID3 two", "y.mp3": "ID3 new"},
		archive.Episode{File: "x.mp3", Title: "Two, remastered", Published: &date},
		archive.Episode{File: "y.mp3", Title: "New", Published: &date}))
	if !strings.Contains(later.Episodes[0].Skip, `"Two", which is already saved`) || later.Episodes[1].Skip != "" {
		t.Errorf("got %+v", later.Episodes)
	}
}

func TestKnownEpisodesGetTheirAudioEvenIfItIsTheSame(t *testing.T) {
	f := newFixture(t)
	f.create(&models.Podcast{PodcastID: "show", Title: "Show", CreatedAt: database.Now()})
	for _, id := range []string{"a", "b"} {
		f.create(&models.Episode{EpisodeID: id, PodcastID: "show", GUID: id, Title: id, PublishedAt: database.Now(), CreatedAt: database.Now()})
	}
	plan := f.planned(folderOf(t, archive.Podcast{Title: "Show"}, map[string]string{"1.mp3": "ID3 same", "2.mp3": "ID3 same"},
		archive.Episode{File: "1.mp3", Title: "a", GUID: "a"},
		archive.Episode{File: "2.mp3", Title: "b", GUID: "b"}))
	if titles := f.run(plan); len(titles) != 2 {
		t.Errorf("got %v", titles)
	}
	if saved, err := f.Library.SavedIDs("show"); err != nil || !saved["a"] || !saved["b"] {
		t.Errorf("got %v, %v", saved, err)
	}
}

func TestMistakesInArchives(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t, archive.Podcast{}, map[string]string{"1.mp3": "ID3"},
		archive.Episode{File: "1.mp3", Title: "One", Duration: -1},
		archive.Episode{File: "./1.mp3", Title: "Two"},
		archive.Episode{Title: "Three"},
		archive.Episode{File: "folder", Title: "Four"})
	if err := os.Mkdir(filepath.Join(folder, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	plan := f.plan(folder)
	for _, want := range []string{
		"the podcast has no title",
		`episode 1 ("One") has a negative duration`,
		`episode 2 ("Two") has the same file as episode 1`,
		`episode 3 ("Three"): its file is missing`,
		`episode 4 ("Four"): "folder" isn't a file`,
	} {
		if !slices.Contains(plan.Problems, want) {
			t.Errorf("%q isn't in %q", want, plan.Problems)
		}
	}
	if err := f.Import(t.Context(), plan, nil); err == nil {
		t.Error("a plan with problems was used")
	}
	if _, err := f.Plan(t.Context(), t.TempDir()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("got %v for a folder without an archive", err)
	}
}

func TestPodcastsWithTheSameTitle(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t, archive.Podcast{Title: "Show"}, nil)
	f.create(&models.Podcast{PodcastID: "feed", RSS: "https://example.com/rss", Title: "Show", CreatedAt: database.Now()})
	if plan := f.planned(folder); plan.Podcast != nil {
		t.Errorf("it might not be the same as %+v, which has an address", plan.Podcast)
	}
	f.create(&models.Podcast{PodcastID: "one", Title: "SHOW", CreatedAt: database.Now()})
	if plan := f.planned(folder); plan.Podcast == nil || plan.Podcast.PodcastID != "one" {
		t.Errorf("got %+v", plan.Podcast)
	}
	f.create(&models.Podcast{PodcastID: "two", Title: "Show", CreatedAt: database.Now()})
	if plan := f.plan(folder); !contains(plan.Problems, "there are 2 podcasts with this title") {
		t.Errorf("got %v", plan.Problems)
	}
}

func TestWhatTheFeedSaidIsKept(t *testing.T) {
	f := newFixture(t)
	now := database.Now()
	rss, check := "https://example.com/rss", false
	// It was checked a moment ago, so importing doesn't contact it.
	f.create(&models.Podcast{
		PodcastID: "show", RSS: rss, Title: "From the feed", Author: "Ann", CheckFeed: true,
		LastSyncAt: &now, NextSyncAt: now.Add(time.Hour), CreatedAt: now,
	})
	plan := f.planned(folderOf(t, archive.Podcast{Title: "Mine", RSS: &rss, CheckFeed: &check, Author: "Ben", Description: "Missing"}, nil))
	if !contains(plan.Notes, "its feed will still be checked") {
		t.Errorf("got %v", plan.Notes)
	}
	f.run(plan)
	var podcast models.Podcast
	if err := f.DB.First(&podcast).Error; err != nil {
		t.Fatal(err)
	}
	if podcast.Title != "From the feed" || podcast.Author != "Ann" || podcast.Description != "Missing" || !podcast.CheckFeed {
		t.Errorf("got %+v", podcast)
	}
}

func TestCanceledImportsContinueLater(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t, archive.Podcast{Title: "Show"}, map[string]string{"1.mp3": "ID3 1", "2.mp3": "ID3 2", "3.mp3": "ID3 3"},
		archive.Episode{File: "1.mp3", Title: "One"},
		archive.Episode{File: "2.mp3", Title: "Two"},
		archive.Episode{File: "3.mp3", Title: "Three"})
	ctx, cancel := context.WithCancel(t.Context())
	err := f.Import(ctx, f.planned(folder), func(int, string) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	if titles := f.run(f.planned(folder)); !slices.Equal(titles, []string{"Two", "Three"}) {
		t.Errorf("got %v", titles)
	}
}
