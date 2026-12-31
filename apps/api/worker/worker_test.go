package worker

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"podfish/api/covers"
	"podfish/api/database"
	"podfish/api/feeds"
	"podfish/api/httpclient"
	"podfish/api/internal/testdb"
	"podfish/api/models"
)

func TestSyncDue(t *testing.T) {
	db := testdb.Open(t)
	client := httpclient.New(netip.MustParsePrefix("127.0.0.0/8"))
	service := feeds.NewService(db, time.Hour, client)
	store, err := covers.NewStore(db, t.TempDir(), client)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>Show %s</title></channel></rss>`, r.URL.Path)
	}))
	defer server.Close()

	// More than are checked at once, so it takes a few rounds.
	const total = 2*concurrency + 1
	for i := range total {
		path := fmt.Sprintf("/%d", i)
		if i == 0 {
			path = "/broken"
		}
		podcast, err := service.AddLater(server.URL+path, "")
		if err != nil {
			t.Fatal(err)
		}
		db.Model(podcast).Update("save_mode", models.SaveNew) // Nobody has to be subscribed then.
	}
	SyncDue(t.Context(), service, store)

	var synced, failed int64
	db.Model(&models.Podcast{}).Where("last_sync_at IS NOT NULL").Count(&synced)
	db.Model(&models.Podcast{}).Where("last_sync_error <> ''").Count(&failed)
	if synced != total-1 || failed != 1 {
		t.Errorf("%d synced and %d failed, want %d and 1", synced, failed, total-1)
	}
}

func TestDeleteExpired(t *testing.T) {
	db := testdb.Open(t)
	now := database.Now()
	db.Create(&models.User{UserID: "user", Username: "user"})
	for name, expiresAt := range map[string]time.Time{"old": now.Add(-time.Second), "current": now.Add(time.Hour)} {
		db.Omit("User").Create(&models.Session{SessionID: name, UserID: "user", TokenHash: name, ExpiresAt: expiresAt})
		db.Create(&models.Link{TokenHash: name, Kind: models.LinkInvite, ExpiresAt: expiresAt})
	}
	deleteExpired(db)

	var sessions, links []string
	db.Model(&models.Session{}).Pluck("session_id", &sessions)
	db.Model(&models.Link{}).Pluck("token_hash", &links)
	if fmt.Sprint(sessions, links) != "[current] [current]" {
		t.Errorf("got sessions %v and links %v", sessions, links)
	}
}
