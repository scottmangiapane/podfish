package covers

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"podfish/api/internal/testdb"
	"podfish/api/models"
)

func pngOf(t *testing.T, width, height int) []byte {
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// claiming edits the header to say an image is larger than it is.
func claiming(data []byte, width, height uint32) []byte {
	data = bytes.Clone(data)
	binary.BigEndian.PutUint32(data[16:], width)
	binary.BigEndian.PutUint32(data[20:], height)
	binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func newStore(t *testing.T) *Store {
	store, err := NewStore(testdb.Open(t), filepath.Join(t.TempDir(), "covers"), http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestGet(t *testing.T) {
	var requests atomic.Int32
	files := map[string][]byte{
		"/large": pngOf(t, 1500, 750),
		"/small": pngOf(t, 100, 100),
		"/huge":  claiming(pngOf(t, 10, 10), 50000, 50000),
		"/text":  []byte("<html>"),
		"/cut":   pngOf(t, 1500, 750)[:200],
		"/heavy": make([]byte, maxFileSize+1),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		time.Sleep(20 * time.Millisecond)
		if data, ok := files[r.URL.Path]; ok {
			w.Write(data)
		} else {
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	store := newStore(t)

	for path, want := range map[string]image.Point{"/large": {X: 600, Y: 300}, "/small": {X: 100, Y: 100}} {
		file, err := store.Get(t.Context(), server.URL+path, Small)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		data, _ := os.ReadFile(file)
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || format != "jpeg" || config.Width != want.X || config.Height != want.Y {
			t.Errorf("%s: got a %dx%d %s, want %v (%v)", path, config.Width, config.Height, format, want, err)
		}
	}
	for _, path := range []string{"/huge", "/text", "/cut", "/heavy", "/missing"} {
		for range 2 {
			if _, err := store.Get(t.Context(), server.URL+path, Small); !errors.Is(err, ErrUnavailable) {
				t.Errorf("%s: got %v, want it to be unavailable", path, err)
			}
		}
	}
	if got := requests.Load(); got != 7 { // Failures aren't retried right away
		t.Errorf("got %d requests, want 7", got)
	}

	file, err := store.Get(t.Context(), server.URL+"/large", Large)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(file)
	if config, _, _ := image.DecodeConfig(bytes.NewReader(data)); config.Width != 1200 || config.Height != 600 {
		t.Errorf("got a %dx%d large copy, want 1200x600", config.Width, config.Height)
	}

	requests.Store(0)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { store.Get(t.Context(), server.URL+"/large?again", Small) })
	}
	wg.Wait()
	if got := requests.Load(); got != 1 {
		t.Errorf("20 people at once caused %d downloads, want 1", got)
	}
}

func TestAverage(t *testing.T) {
	src := image.NewNRGBA(image.Rect(10, 10, 15, 14)) // Doesn't start at 0, and has an odd width
	for y := 10; y < 14; y++ {
		for x := 10; x < 15; x++ {
			if y >= 12 { // The top half stays transparent
				src.Set(x, y, color.NRGBA{R: uint8(100 * (x % 2)), A: 255})
			}
		}
	}
	got := average(src, 2)
	if got.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Fatalf("got %v", got.Bounds())
	}
	if top, want := got.RGBAAt(1, 0), (color.RGBA{255, 255, 255, 255}); top != want {
		t.Errorf("got %v for transparent pixels, want white", top)
	}
	if bottom, want := got.RGBAAt(1, 1), (color.RGBA{50, 0, 0, 255}); bottom != want {
		t.Errorf("got %v, want the average %v", bottom, want)
	}
}

func TestMainColor(t *testing.T) {
	black, white := color.RGBA{A: 255}, color.RGBA{255, 255, 255, 255}
	red, blue := color.RGBA{200, 0, 10, 255}, color.RGBA{0, 0, 200, 255}
	for name, test := range map[string]struct {
		stripes []color.RGBA
		want    string
	}{
		"gray":                          {[]color.RGBA{black, white, {128, 128, 128, 255}}, ""},
		"mostly black":                  {[]color.RGBA{black, black, black, blue}, "#0000c8"},
		"the most common color":         {[]color.RGBA{red, blue, red, white}, "#c8000a"},
		"both sides of the color wheel": {[]color.RGBA{{200, 0, 10, 255}, {200, 10, 0, 255}, blue}, "#c80505"},
	} {
		img := image.NewRGBA(image.Rect(0, 0, 10*len(test.stripes), 40))
		for x := range img.Bounds().Dx() {
			for y := range 40 {
				img.SetRGBA(x, y, test.stripes[x/10])
			}
		}
		if got := mainColor(img); got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}

func TestDeleteUnused(t *testing.T) {
	store := newStore(t)
	for name, age := range map[string]time.Duration{"old.jpg": keepUnused + time.Hour, "recent.jpg": keepUnused - time.Hour} {
		path := filepath.Join(store.dir, name)
		date := time.Now().Add(-age)
		if err := errors.Join(os.WriteFile(path, []byte("x"), 0o600), os.Chtimes(path, date, date)); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.DeleteUnused(); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(store.dir)
	if len(entries) != 1 || entries[0].Name() != "recent.jpg" {
		t.Fatalf("got %v, want only recent.jpg", entries)
	}
}

func TestSavedCoversAreKept(t *testing.T) {
	store := newStore(t)
	now := time.Now()
	for _, value := range []any{
		&models.Podcast{PodcastID: "p", RSS: "p", ImageURL: "podcast"},
		&models.Podcast{PodcastID: "q", ImageURL: "imported:1"},
		&models.Episode{EpisodeID: "saved", PodcastID: "p", GUID: "1", ImageURL: "saved"},
		&models.Episode{EpisodeID: "other", PodcastID: "p", GUID: "2", ImageURL: "other"},
		&models.SavedEpisode{EpisodeID: "saved", Path: "x.mp3"},
	} {
		if err := store.db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	old := now.Add(-2 * keepUnused)
	for _, url := range []string{"podcast", "saved", "other", "imported:1"} {
		for _, size := range []Size{Small, Large} {
			if err := errors.Join(os.WriteFile(store.path(url, size), []byte("x"), 0o600), os.Chtimes(store.path(url, size), old, old)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := store.DeleteUnused(); err != nil {
		t.Fatal(err)
	}
	for url, want := range map[string]bool{"podcast": true, "saved": true, "other": false, "imported:1": true} {
		for _, size := range []Size{Small, Large} {
			if _, err := os.Stat(store.path(url, size)); (err == nil) != want {
				t.Errorf("%s: kept is %v, want %v", url, err == nil, want)
			}
		}
	}
}
