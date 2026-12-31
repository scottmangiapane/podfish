package directory

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestCoverTokens(t *testing.T) {
	d := New(nil, "", "key", "secret")
	const image = "https://example.com/cover.jpg"
	if got, ok := d.CoverURL(d.CoverToken(image)); !ok || got != image {
		t.Errorf("got %q, %v", got, ok)
	}
	other := New(nil, "", "key", "other secret")
	for _, token := range []string{"", "abc", "!", other.CoverToken(image)} {
		if _, ok := d.CoverURL(token); ok {
			t.Errorf("%q should be rejected", token)
		}
	}
}

func TestPopularKeepsTheOrder(t *testing.T) {
	index := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var guids []string
		if err := json.NewDecoder(r.Body).Decode(&guids); err != nil || len(guids) > batchSize || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("got %v, %v, %v", guids, err, r.Header)
		}
		slices.Reverse(guids)
		var feeds []map[string]any
		for _, guid := range guids {
			feeds = append(feeds, map[string]any{"podcastGuid": guid, "title": guid, "url": "https://example.com/" + guid})
		}
		json.NewEncoder(w).Encode(map[string]any{"feeds": feeds})
	}))
	defer index.Close()
	podcasts, err := New(index.Client(), index.URL, "key", "secret").Popular(t.Context(), "All")
	var got []string
	for _, podcast := range podcasts {
		got = append(got, podcast.Title)
	}
	if err != nil || len(got) == 0 || fmt.Sprint(got) != fmt.Sprint(popular["All"]) {
		t.Errorf("got %v, %v", got, err)
	}
}
