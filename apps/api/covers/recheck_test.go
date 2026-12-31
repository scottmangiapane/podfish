package covers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"podfish/api/models"
)

func TestRecheck(t *testing.T) {
	type reply struct {
		etag   string
		data   []byte
		status int
	}
	var mutex sync.Mutex
	first, second := pngOf(t, 700, 700), pngOf(t, 500, 500)
	current, answers := reply{`"1"`, first, http.StatusOK}, []int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		status := current.status
		if status == http.StatusOK && current.etag != "" && r.Header.Get("If-None-Match") == current.etag {
			status = http.StatusNotModified
		}
		answers = append(answers, status)
		w.Header().Set("ETag", current.etag)
		w.WriteHeader(status)
		if status == http.StatusOK {
			w.Write(current.data)
		}
	}))
	defer server.Close()
	store := newStore(t)
	url := server.URL + "/cover"
	get := func() string {
		t.Helper()
		path, err := store.Get(t.Context(), url, Small)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(path)
		return string(data)
	}
	original := get()

	for _, step := range []struct {
		name    string
		reply   reply
		answer  int
		address string
		changed bool
	}{
		{"not modified", reply{`"1"`, first, http.StatusOK}, http.StatusNotModified, url, false},
		{"the same image again", reply{"", first, http.StatusOK}, http.StatusOK, url, false},
		{"broken", reply{`"2"`, []byte("<html>"), http.StatusOK}, http.StatusOK, url, false},
		{"gone", reply{`"2"`, nil, http.StatusNotFound}, http.StatusNotFound, url, false},
		{"new image", reply{`"2"`, second, http.StatusOK}, http.StatusOK, url + "#1", true},
	} {
		get()
		mutex.Lock()
		current = step.reply
		before := len(answers)
		mutex.Unlock()
		store.db.Model(&models.Cover{}).Where("url = ?", url).Update("checked_at", time.Now().UTC().Add(-recheckAfter))
		if got := get(); got != original {
			t.Errorf("%s: didn't keep the old one until the check was done", step.name)
		}
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			var cover models.Cover
			store.db.Take(&cover, "url = ?", url)
			if time.Since(cover.CheckedAt) < time.Hour {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: never checked", step.name)
			}
		}
		if len(answers) != before+1 || answers[before] != step.answer {
			t.Errorf("%s: got answers %v, want one %d", step.name, answers[before:], step.answer)
		}
		if got := get(); (got != original) != step.changed || store.Address(url) != step.address {
			t.Errorf("%s: changed is %v and the address is %q", step.name, got != original, store.Address(url))
		}
	}

	restarted, err := NewStore(store.db, store.dir, http.DefaultClient)
	if err != nil || restarted.Address(url) != url+"#1" || restarted.ETag(url, Small) == restarted.ETag(url+"?", Small) {
		t.Errorf("got %q after a restart, %v", restarted.Address(url), err)
	}
}
