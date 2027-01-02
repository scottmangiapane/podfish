package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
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

type fixture struct {
	*testing.T
	*Commands
	podcasts string
}

func newFixture(t *testing.T) *fixture {
	db := testdb.Open(t)
	client := httpclient.New(netip.MustParsePrefix("127.0.0.0/8"))
	store, err := covers.NewStore(db, t.TempDir(), client)
	if err != nil {
		t.Fatal(err)
	}
	podcasts := t.TempDir()
	f := &fixture{t, &Commands{
		Covers: store, DB: db, Feeds: feeds.NewService(db, time.Hour, client), Library: library.New(db, podcasts, client, store),
	}, podcasts}
	for _, name := range []string{"ann", "ben"} {
		f.create(&models.User{UserID: name, Username: name, CreatedAt: database.Now()})
	}
	return f
}

func (f *fixture) create(value any) {
	f.Helper()
	if err := f.DB.Create(value).Error; err != nil {
		f.Fatal(err)
	}
}

func (f *fixture) run(input string, args ...string) (string, error) {
	var out bytes.Buffer
	f.In, f.Out = strings.NewReader(input), &out
	err := f.Commands.Run(f.Context(), args)
	return out.String(), err
}

func (f *fixture) must(args ...string) string {
	f.Helper()
	out, err := f.run("", args...)
	if err != nil {
		f.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func (f *fixture) episodes() map[string]models.Episode {
	f.Helper()
	var episodes []models.Episode
	if err := f.DB.Find(&episodes).Error; err != nil {
		f.Fatal(err)
	}
	byTitle := map[string]models.Episode{}
	for _, episode := range episodes {
		if _, ok := byTitle[episode.Title]; ok {
			f.Errorf("there are two episodes named %q", episode.Title)
		}
		byTitle[episode.Title] = episode
	}
	return byTitle
}

func (f *fixture) podcast() models.Podcast {
	f.Helper()
	var found []models.Podcast
	f.DB.Find(&found)
	if len(found) != 1 {
		f.Fatalf("got %d podcasts, want 1", len(found))
	}
	return found[0]
}

// exported reads what was written next to the audio.
func (f *fixture) exported() (string, *archive.Archive) {
	f.Helper()
	folder := filepath.Join(f.podcasts, f.podcast().Folder)
	data, err := os.ReadFile(filepath.Join(folder, archive.FileName))
	if err != nil {
		f.Fatal(err)
	}
	decoded, err := archive.Decode(data)
	if err != nil {
		f.Fatal(err)
	}
	return folder, decoded
}

func imageOf(shade uint8) string {
	picture := image.NewGray(image.Rect(0, 0, 20, 20))
	for i := range picture.Pix {
		picture.Pix[i] = color.Gray{Y: shade}.Y
	}
	var out bytes.Buffer
	png.Encode(&out, picture)
	return out.String()
}

// folderOf writes an archive, with each episode's title as its audio.
func folderOf(t *testing.T, podcast map[string]any, episodes ...map[string]any) string {
	t.Helper()
	folder := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("cover.jpg", imageOf(1)) // The name is wrong, since it's a PNG.
	write("art.png", imageOf(2))
	for i, episode := range episodes {
		if episode["file"] == nil {
			episode["file"] = fmt.Sprintf("%d.mp3", i)
			write(episode["file"].(string), fmt.Sprintf("ID3 %v", episode["title"]))
		}
	}
	data, _ := json.Marshal(map[string]any{"version": 1, "podcast": podcast, "episodes": episodes})
	write(archive.FileName, string(data))
	return folder
}

type item struct{ guid, title, date string }

func feedOf(t *testing.T, items ...item) string {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/audio") {
			fmt.Fprint(w, "ID3 from the feed", r.URL.Path)
			return
		}
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Live show</title>`)
		for _, item := range items {
			fmt.Fprintf(w, `<item><guid>%s</guid><title>%s</title><pubDate>%s</pubDate><enclosure url="http://%s/audio/%s" type="audio/mpeg"/></item>`,
				item.guid, item.title, item.date, r.Host, item.guid)
		}
		fmt.Fprint(w, `</channel></rss>`)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestImportWithoutAFeed(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t,
		map[string]any{"title": "Gone", "rss": nil, "author": "Ann", "description": "<b>Hi</b><script>x</script>", "cover": "cover.jpg"},
		map[string]any{"title": "First", "published": "2015-03-04", "image": "art.png", "duration": 60},
		map[string]any{"title": "Second", "published": "2015-03-05T23:00:00-05:00", "guid": "two", "image": "cover.jpg"},
		map[string]any{"title": "Undated", "published": nil},
	)

	out := f.must("import", "--check", folder)
	if !strings.Contains(out, "3 new, 0 that Podfish knows") {
		t.Errorf("got %s", out)
	}
	var count int64
	if f.DB.Model(&models.Podcast{}).Count(&count); count != 0 {
		t.Fatal("checking changed something")
	}
	f.must("import", folder)

	podcast := f.podcast()
	if podcast.RSS != "" || podcast.CheckFeed || podcast.Author != "Ann" || podcast.Description != "<b>Hi</b>" {
		t.Errorf("got %+v", podcast)
	}
	episodes := f.episodes()
	second := episodes["Second"]
	if len(episodes) != 3 || second.GUID != "two" || !second.PublishedAt.Equal(time.Date(2015, 3, 6, 4, 0, 0, 0, time.UTC)) {
		t.Errorf("got %+v", episodes)
	}
	if second.ImageURL != "" || episodes["First"].ImageURL == "" {
		t.Error("only images that differ from the cover should be kept")
	}
	for _, size := range []covers.Size{covers.Small, covers.Large} {
		for _, url := range []string{podcast.ImageURL, episodes["First"].ImageURL} {
			if _, err := f.Covers.Get(t.Context(), url, size); err != nil {
				t.Errorf("there's no copy of %s: %v", url, err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(folder, "0.mp3")); err != nil {
		t.Error("the archive's own files should stay")
	}

	// What's next to the audio has to be enough to do it all again somewhere else.
	exportedTo, exported := f.exported()
	if exported.Podcast.Cover != "cover.png" || exported.Podcast.RSS != nil || len(exported.Episodes) != 3 {
		t.Errorf("got %+v", exported)
	}
	again := newFixture(t)
	again.must("import", exportedTo)
	_, copied := again.exported()
	for i := range copied.Episodes { // The IDs in file names are different.
		copied.Episodes[i].File, exported.Episodes[i].File = "", ""
		copied.Episodes[i].Image, exported.Episodes[i].Image = "", ""
	}
	want, _ := archive.Encode(*exported)
	if got, _ := archive.Encode(*copied); !bytes.Equal(got, want) {
		t.Errorf("got %s\nwant %s", got, want)
	}

	before, _ := json.Marshal(f.episodes())
	for range 2 {
		if out := f.must("import", folder); !strings.Contains(out, "0 new, 0 that Podfish knows but hasn't saved, 3 skipped") {
			t.Errorf("importing again should do nothing: %s", out)
		}
	}
	if after, _ := json.Marshal(f.episodes()); !bytes.Equal(before, after) {
		t.Error("importing again changed something")
	}

	// A better title doesn't make it another episode.
	renamed := folderOf(t, map[string]any{"title": "gone", "rss": nil}, map[string]any{"title": "1: First", "published": "2014-01-01"})
	os.WriteFile(filepath.Join(renamed, "0.mp3"), []byte("ID3 First"), 0o600)
	if out := f.must("import", renamed); !strings.Contains(out, "1 skipped") {
		t.Errorf("got %s", out)
	}
	if !strings.Contains(f.must("subscribe", "Ann", "GONE"), "Subscribed ann") ||
		!strings.Contains(f.must("subscribe", "ann", podcast.PodcastID), "already subscribed") {
		t.Error("expected a subscription")
	}
}

func TestImportAlongsideAFeed(t *testing.T) {
	f := newFixture(t)
	rss := feedOf(t,
		item{"a", "1: The Start", "Wed, 04 Mar 2015 23:30:00 GMT"},
		item{"b", "Rerun", "Thu, 05 Mar 2015 10:00:00 GMT"},
		item{"c", "Rerun", "Thu, 05 Mar 2015 18:00:00 GMT"},
		item{"d", "Other", "Fri, 06 Mar 2015 10:00:00 GMT"},
	)
	podcast := map[string]any{"title": "My name for it", "rss": rss}
	folder := folderOf(t, podcast,
		map[string]any{"title": "1_ The Start", "published": "2015-03-05"}, // A day off.
		map[string]any{"title": "Rerun", "published": "2015-03-05", "guid": "c"},
		map[string]any{"title": "Removed", "published": "2015-03-06", "guid": "gone"},
	)
	f.must("import", folder)
	episodes := map[string]models.Episode{}
	var all []models.Episode
	f.DB.Find(&all)
	for _, episode := range all {
		episodes[episode.GUID] = episode
	}
	if len(all) != 5 || episodes["a"].Title != "1: The Start" || episodes["gone"].InFeed || !episodes["a"].InFeed {
		t.Errorf("got %+v", all)
	}
	_, exported := f.exported()
	if exported.Podcast.Title != "Live show" || len(exported.Episodes) != 3 {
		t.Errorf("got %+v", exported)
	}

	unclear := folderOf(t, podcast, map[string]any{"title": "Rerun", "published": "2015-03-05"})
	if out, err := f.run("", "import", unclear); err == nil || !strings.Contains(out, "could be any of 2") {
		t.Errorf("got %s, %v", out, err)
	}
	suspicious := folderOf(t, podcast, map[string]any{"title": "Also", "published": "2015-03-06", "guid": "d"})
	if out := f.must("import", "--check", suspicious); !strings.Contains(out, "Is that the same one?") {
		t.Errorf("got %s", out)
	}
}

func TestImportProblems(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.mp3")
	os.WriteFile(outside, []byte("ID3 secret"), 0o600)
	good := func() map[string]any { return map[string]any{"title": "One", "published": "2015-03-04"} }
	with := func(key string, value any) map[string]any { episode := good(); episode[key] = value; return episode }
	show := map[string]any{"title": "Show", "rss": nil}
	for name, test := range map[string]struct {
		podcast  map[string]any
		episodes []map[string]any
		want     string
	}{
		"no address given":   {map[string]any{"title": "Show"}, nil, "set it to null"},
		"made-up address":    {map[string]any{"title": "Show", "rss": "unknown"}, nil, "rss isn't an address"},
		"nothing to check":   {map[string]any{"title": "Show", "rss": nil, "check_feed": true}, nil, "rss is null"},
		"dead feed":          {map[string]any{"title": "Show", "rss": "http://127.0.0.1:1/"}, nil, "set check_feed to false"},
		"misspelled field":   {show, []map[string]any{with("pubDate", "x")}, "unknown field"},
		"no date given":      {show, []map[string]any{{"title": "One"}}, `no "published"`},
		"unclear date":       {show, []map[string]any{with("published", "03/04/2015")}, "isn't a date"},
		"placeholder date":   {show, []map[string]any{with("published", "1970-01-01")}, "can't be from"},
		"no title":           {show, []map[string]any{with("title", " ")}, "has no title"},
		"missing file":       {show, []map[string]any{with("file", "nope.mp3")}, "doesn't exist"},
		"path to somewhere":  {show, []map[string]any{with("file", outside)}, "isn't inside"},
		"path out":           {show, []map[string]any{with("file", "../x.mp3")}, "isn't inside"},
		"not audio":          {show, []map[string]any{with("file", "podfish.json")}, "isn't audio"},
		"not an image":       {show, []map[string]any{with("image", "0.mp3")}, "can't be used as an image"},
		"same guid":          {show, []map[string]any{with("guid", "x"), with("guid", "x")}, "same guid"},
		"same title and day": {show, []map[string]any{good(), good()}, "same title and date"},
	} {
		f := newFixture(t)
		folder := folderOf(t, test.podcast, test.episodes...)
		os.Symlink(outside, filepath.Join(folder, "link.mp3"))
		out, err := f.run("", "import", folder)
		if err == nil || !strings.Contains(out, test.want) {
			t.Errorf("%s: got %v and %s", name, err, out)
		}
		var count int64
		if f.DB.Model(&models.Podcast{}).Count(&count); count != 0 {
			t.Errorf("%s: something was imported", name)
		}
	}
	f := newFixture(t)
	folder := folderOf(t, show, with("file", "link.mp3"))
	os.Symlink(outside, filepath.Join(folder, "link.mp3"))
	if out, err := f.run("", "import", folder); err == nil || !strings.Contains(out, "isn't inside") {
		t.Errorf("it followed a link: %v %s", err, out)
	}
}

func TestInterruptedImport(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t, map[string]any{"title": "Show", "rss": nil},
		map[string]any{"title": "One", "published": "2015-03-04"},
		map[string]any{"title": "Two", "published": "2015-03-05"},
		map[string]any{"title": "Three", "published": "2015-03-06"})
	// The second one can't be read anymore after it's been checked.
	worker := f.importer()
	plan, err := worker.Plan(t.Context(), folder)
	if err != nil || len(plan.Problems) > 0 {
		t.Fatal(err, plan)
	}
	second := filepath.Join(folder, "1.mp3")
	os.Rename(second, second+".moved")
	if err := worker.Import(t.Context(), plan, func(int, string) {}); err == nil {
		t.Fatal("expected an error")
	}
	os.Rename(second+".moved", second)
	if out := f.must("import", folder); !strings.Contains(out, "2 new, 0 that Podfish knows but hasn't saved, 1 skipped") {
		t.Errorf("got %s", out)
	}
	if episodes := f.episodes(); len(episodes) != 3 {
		t.Errorf("got %v", episodes)
	}
	entries, _ := os.ReadDir(filepath.Join(f.podcasts, f.podcast().Folder))
	if len(entries) != 4 {
		t.Errorf("got %v, want 3 episodes and their details", entries)
	}
}

func TestChangeFeed(t *testing.T) {
	f := newFixture(t)
	folder := folderOf(t, map[string]any{"title": "Lapsed", "rss": "https://example.com/old", "check_feed": false},
		map[string]any{"title": "Start", "published": "2015-03-04"},
		map[string]any{"title": "Special", "published": "2015-03-05"})
	f.must("import", folder)
	f.must("subscribe", "ann", "Lapsed")
	kept := f.podcast()
	start := f.episodes()["Start"]
	f.create(&models.Progress{UserID: "ann", EpisodeID: start.EpisodeID, Position: 5, UpdatedAt: database.Now()})

	// Someone added the new link before the admin changed it.
	rss := feedOf(t, item{"a", "Start", "Wed, 04 Mar 2015 12:00:00 GMT"}, item{"b", "New", "Mon, 05 Jan 2026 12:00:00 GMT"})
	other, err := f.Feeds.Add(t.Context(), rss)
	if err != nil {
		t.Fatal(err)
	}
	f.must("subscribe", "ben", other.PodcastID)
	var queued models.Episode
	f.DB.First(&queued, "podcast_id = ?", other.PodcastID)
	f.create(&models.QueueItem{UserID: "ben", EpisodeID: queued.EpisodeID})

	f.create(&models.SavedEpisode{EpisodeID: queued.EpisodeID, Path: "x/y.mp3"})
	if _, err := f.run("y\n", "change-feed", "Lapsed", rss); err == nil || !strings.Contains(err.Error(), "Storage page") {
		t.Errorf("saved files should be protected: %v", err)
	}
	f.DB.Delete(&models.SavedEpisode{}, "episode_id = ?", queued.EpisodeID)

	out, err := f.run("\n", "change-feed", "Lapsed", rss)
	if err == nil || !strings.Contains(out, "has 1 of them already. It also has 1 that") || !strings.Contains(out, "has 1 subscriber.") {
		t.Errorf("got %v and %s", err, out)
	}
	var count int64
	if f.DB.Model(&models.Podcast{}).Count(&count); count != 2 || f.DB.First(&kept, "podcast_id = ?", kept.PodcastID).Error != nil || kept.CheckFeed {
		t.Fatal("it changed something without a yes")
	}

	if out, err := f.run("y\n", "change-feed", "Lapsed", rss); err != nil {
		t.Fatal(err, out)
	}
	changed := f.podcast()
	if changed.PodcastID != kept.PodcastID || changed.RSS != rss || !changed.CheckFeed {
		t.Errorf("got %+v", changed)
	}
	if err := f.Feeds.Sync(t.Context(), &changed); err != nil {
		t.Fatal(err)
	}
	episodes := f.episodes()
	if len(episodes) != 3 || episodes["Start"].EpisodeID != start.EpisodeID || episodes["Start"].GUID != "a" || episodes["Special"].InFeed {
		t.Errorf("got %+v", episodes)
	}
	var subscribers []string
	f.DB.Model(&models.Subscription{}).Order("user_id").Pluck("user_id", &subscribers)
	var ben models.User
	f.DB.First(&ben, "user_id = 'ben'")
	var version int
	f.DB.Table("users").Where("user_id = 'ben'").Pluck("queue_version", &version)
	if fmt.Sprint(subscribers) != "[ann ben]" || version != 1 {
		t.Errorf("got %v and queue version %d", subscribers, version)
	}
	if err := f.DB.First(&models.Progress{}, "episode_id = ?", start.EpisodeID).Error; err != nil {
		t.Error("the history of the one that's kept was lost")
	}
	if found, err := f.Feeds.Find("https://example.com/old"); err != nil || found.PodcastID != kept.PodcastID {
		t.Error("the old address should still find it")
	}
}

func TestUnclearNames(t *testing.T) {
	f := newFixture(t)
	for i := range 2 {
		f.create(&models.Podcast{PodcastID: fmt.Sprint("id", i), RSS: fmt.Sprint("https://example.com/", i), Title: "Same", CreatedAt: database.Now()})
	}
	if out, err := f.run("", "subscribe", "ann", "same"); err == nil || !strings.Contains(out, "id1  0 episodes") {
		t.Errorf("got %v and %s", err, out)
	}
	f.must("subscribe", "ann", "id1")
	for _, args := range [][]string{{"subscribe", "ann", "nothing"}, {"subscribe", "nobody", "id1"}, {"import"}, {"oops"}} {
		if _, err := f.run("", args...); err == nil {
			t.Errorf("%v should fail", args)
		}
	}
}

func TestImportAfterAddingADeadFeed(t *testing.T) {
	for _, title := range []string{"", "From another app"} {
		f := newFixture(t)
		rss := "http://127.0.0.1:1/"
		added, err := f.Feeds.AddLater(rss, title)
		if err != nil {
			t.Fatal(err)
		}
		f.must("subscribe", "ann", added.PodcastID)
		folder := folderOf(t, map[string]any{"title": "Show", "rss": rss, "check_feed": false, "cover": "cover.jpg"},
			map[string]any{"title": "One", "published": "2015-03-04"})

		if out := f.must("import", "--check", folder); !strings.Contains(out, "never worked") || !strings.Contains(out, "1 new") {
			t.Errorf("got %s", out)
		}
		if !f.podcast().CheckFeed {
			t.Error("checking changed something")
		}
		f.must("import", folder)
		want := title
		if want == "" {
			want = "Show"
		}
		podcast := f.podcast()
		if podcast.PodcastID != added.PodcastID || podcast.CheckFeed || podcast.Title != want || podcast.ImageURL == "" || len(f.episodes()) != 1 {
			t.Errorf("got %+v", podcast)
		}
		if out := f.must("import", folder); !strings.Contains(out, "1 skipped") {
			t.Errorf("got %s", out)
		}
	}
}

func TestChangeCover(t *testing.T) {
	f := newFixture(t)
	f.must("import", folderOf(t, map[string]any{"title": "Show", "rss": nil, "cover": "cover.jpg"},
		map[string]any{"title": "One", "published": "2015-03-04"}))
	before := f.podcast()
	var picture bytes.Buffer
	if err := gif.Encode(&picture, image.NewGray(image.Rect(0, 0, 30, 30)), nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "new")
	os.WriteFile(path, picture.Bytes(), 0o600)

	for range 2 { // Doing it again is fine.
		f.must("change-cover", "show", path)
		podcast := f.podcast()
		folder, exported := f.exported()
		if podcast.ImageURL == before.ImageURL || exported.Podcast.Cover != "cover.gif" {
			t.Errorf("got %+v and %+v", podcast, exported.Podcast)
		}
		if _, err := f.Covers.Get(t.Context(), podcast.ImageURL, covers.Small); err != nil {
			t.Error(err)
		}
		if data, _ := os.ReadFile(filepath.Join(folder, "cover.gif")); !bytes.Equal(data, picture.Bytes()) {
			t.Error("the original wasn't kept")
		}
		if entries, _ := os.ReadDir(folder); len(entries) != 3 {
			t.Errorf("got %v, want the old cover to be gone", entries)
		}
	}

	changed := f.podcast()
	os.WriteFile(path, []byte("not an image"), 0o600)
	if _, err := f.run("", "change-cover", "show", path); err == nil {
		t.Error("expected an error")
	}
	f.DB.Model(&models.Podcast{}).Where("1 = 1").Update("check_feed", true)
	if _, err := f.run("", "change-cover", "show", path); err == nil || !strings.Contains(err.Error(), "from its feed") {
		t.Errorf("got %v", err)
	}
	if f.podcast().ImageURL != changed.ImageURL {
		t.Error("a failure changed the cover")
	}
}
