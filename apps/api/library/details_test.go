package library

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"podfish/api/archive"
	"podfish/api/models"
)

func pictureOf(size int) []byte {
	var out bytes.Buffer
	png.Encode(&out, image.NewGray(image.Rect(0, 0, size, size)))
	return out.Bytes()
}

func (f *fixture) details(folder string) *archive.Archive {
	f.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, folder, archive.FileName))
	f.must(err)
	decoded, err := archive.Decode(data)
	f.must(err)
	return decoded
}

func TestDetailsAndImages(t *testing.T) {
	f := newFixture(t)
	requests := map[string]int{}
	f.respond = func(w http.ResponseWriter, r *http.Request) {
		requests[r.URL.Path]++
		switch r.URL.Path {
		case "/cover", "/same-as-cover":
			w.Write(pictureOf(10))
		case "/new-cover":
			w.Write(pictureOf(11))
		case "/art":
			w.Write(pictureOf(12))
		case "/broken":
			fmt.Fprint(w, "<svg onload=alert(1)>")
		default:
			fmt.Fprint(w, audio)
		}
	}
	setPodcast := func(column, value string) {
		f.must(f.db.Model(&models.Podcast{}).Where("podcast_id = 'show'").Update(column, value).Error)
	}
	setPodcast("image_url", f.server.URL+"/cover")
	for id, image := range map[string]string{"a": "/art", "b": "/art", "c": "/same-as-cover", "d": "/broken", "e": "/cover"} {
		f.addEpisode(id, "Episode "+id, day)
		f.must(f.db.Model(&models.Episode{}).Where("episode_id = ?", id).Update("image_url", f.server.URL+image).Error)
		f.must(f.Request(id))
	}
	f.work()

	folder := "Show [show]"
	details := f.details(folder)
	art := details.Episodes[0].Image
	if details.Podcast.Cover != "cover.png" || art == "" || details.Episodes[1].Image != art {
		t.Errorf("got %+v", details)
	}
	for _, episode := range details.Episodes[2:] {
		if episode.Image != "" {
			t.Errorf("%q should go without its own image", episode.Title)
		}
	}
	f.must(f.UpdateDetails("show"))
	for path, count := range map[string]int{"/cover": 1, "/art": 1, "/same-as-cover": 1, "/broken": 1} {
		if requests[path] != count {
			t.Errorf("%s was downloaded %d times, want %d", path, requests[path], count)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(f.dir, folder, art)); !bytes.Equal(data, pictureOf(12)) {
		t.Error("the original should be kept as it is")
	}

	// A new title or cover changes the details, but not where they are.
	setPodcast("title", "Renamed")
	setPodcast("image_url", f.server.URL+"/new-cover")
	f.must(f.UpdateDetails("show"))
	f.must(f.db.Model(&models.Podcast{}).Where("podcast_id = 'show'").Update("cover_tried_at", nil).Error)
	f.must(f.UpdateDetails("show"))
	if details = f.details(folder); details.Podcast.Title != "Renamed" {
		t.Errorf("got %+v", details.Podcast)
	}
	if data, _ := os.ReadFile(filepath.Join(f.dir, folder, "cover.png")); !bytes.Equal(data, pictureOf(11)) {
		t.Error("the cover wasn't updated")
	}

	f.must(f.Remove("a"))
	if _, err := os.Stat(filepath.Join(f.dir, folder, art)); err != nil {
		t.Error("another episode still uses the image")
	}
	f.must(f.Remove("b"))
	f.updateChangedDetails(context.Background())
	if _, err := os.Stat(filepath.Join(f.dir, folder, art)); err == nil {
		t.Error("the image was left behind")
	}
	if details = f.details(folder); len(details.Episodes) != 3 {
		t.Errorf("got %+v", details.Episodes)
	}
	f.must(f.RemovePodcast("show"))
	f.updateChangedDetails(context.Background())
	if _, err := os.Stat(filepath.Join(f.dir, folder)); err == nil {
		t.Error("the folder was left behind")
	}

	f.must(f.Request("a"))
	f.work()
	if details = f.details(folder); details.Podcast.Cover == "" || details.Episodes[0].Image == "" {
		t.Error("saving it again should bring back its images")
	}
}

func TestFoldersFromBefore(t *testing.T) {
	f := newFixture(t)
	save := func(podcastID, episodeID, path string) {
		f.create(&models.Episode{EpisodeID: episodeID, PodcastID: podcastID, GUID: episodeID, Title: episodeID, PublishedAt: day})
		f.create(&models.SavedEpisode{EpisodeID: episodeID, Path: path})
	}
	for _, id := range []string{"12345678-a", "12345678-b", "other"} {
		f.create(&models.Podcast{PodcastID: id, RSS: id, Title: "Same", SaveMode: models.SaveOff})
	}
	save("show", "1", "Show/1.mp3")
	save("12345678-a", "2", "Same/2.mp3")
	save("12345678-b", "3", "Same/3.mp3")
	for id, want := range map[string]string{
		"show":       "Show", // Nobody else uses it.
		"12345678-a": "Same [12345678]",
		"12345678-b": "Same [12345678-b]", // Unlikely, but then the whole ID is needed.
		"other":      "Same [other]",
	} {
		if _, err := f.folder("12345678-a"); err != nil { // So that the order is always the same.
			t.Fatal(err)
		}
		if got, err := f.folder(id); err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", id, got, err, want)
		}
	}
	for _, name := range []string{"Show/1.mp3", "Same/2.mp3"} {
		f.must(os.MkdirAll(filepath.Join(f.dir, filepath.Dir(name)), 0o755))
		f.must(os.WriteFile(filepath.Join(f.dir, name), []byte(audio), 0o600))
	}
	f.updateAllDetails(context.Background())
	if details := f.details("Show"); len(details.Episodes) != 1 {
		t.Errorf("got %+v", details)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "Same [12345678]")); err == nil {
		t.Error("there's nothing in its own folder to describe yet")
	}
	f.wantFiles("Same/2.mp3", "Show/1.mp3")
}

func TestImportedEpisodesAreNotDownloaded(t *testing.T) {
	f := newFixture(t)
	f.create(&models.Episode{EpisodeID: "a", PodcastID: "show", GUID: "a", Title: "Imported", PublishedAt: day})
	f.must(f.SetMode("show", models.SaveAll))
	f.work()
	if saved := f.get("a"); saved.EpisodeID != "" {
		t.Errorf("got %+v", saved)
	}
}

func TestAdoptKeepsWhatTheServerSaved(t *testing.T) {
	f := newFixture(t)
	f.addEpisode("a", "One", day)
	f.must(f.Request("a"))
	f.work()
	path := filepath.Join(t.TempDir(), "x.mp3")
	f.must(os.WriteFile(path, []byte("ID3 from an archive"), 0o600))
	file, err := os.Open(path)
	f.must(err)
	defer file.Close()
	var episode models.Episode
	f.db.First(&episode, "episode_id = 'a'")
	if added, err := f.Adopt(&episode, file); added || err != nil {
		t.Errorf("got %v, %v", added, err)
	}
	f.wantFiles("Show [show]/2026-12-26 One [a].mp3")
	if data, _ := os.ReadFile(filepath.Join(f.dir, f.get("a").Path)); !strings.HasPrefix(string(data), audio) {
		t.Error("a saved file was replaced")
	}
}
