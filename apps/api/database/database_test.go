package database

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCloseLeavesEverythingInOneFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Close(db); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
		t.Error("changes were left outside of the database file")
	}
}

func TestMigratingPodcastsKeepsWhatBelongsToThem(t *testing.T) {
	all := migrations
	defer func() { migrations = all }()
	files, err := fs.Glob(all, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	before := fstest.MapFS{}
	for _, name := range files {
		if name < "migrations/010" {
			data, _ := fs.ReadFile(all, name)
			before[name] = &fstest.MapFile{Data: data}
		}
	}
	migrations = before
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`INSERT INTO users (user_id, username, password_hash, is_admin, created_at) VALUES ('u', 'u', '', TRUE, '2026-01-01')`,
		`INSERT INTO podcasts (podcast_id, rss, title, author, description, image_url, etag, last_modified, last_sync_error, failure_count,
			next_sync_at, created_at, save_mode) VALUES ('p', 'https://example.com', 'Show', '', '', '', '', '', '', 0, '2026-01-01', '2026-01-01', 'all')`,
		`INSERT INTO episodes (episode_id, podcast_id, guid, title, description, published_at, duration, audio_url, image_url, created_at)
			VALUES ('e', 'p', 'e', 'One', '', '2026-01-01', 0, '', '', '2026-01-01')`,
		`INSERT INTO subscriptions (user_id, podcast_id, created_at) VALUES ('u', 'p', '2026-01-01')`,
		`INSERT INTO old_feeds (rss, podcast_id) VALUES ('https://old.example.com', 'p')`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := Close(db); err != nil {
		t.Fatal(err)
	}

	migrations = all
	if db, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer Close(db)
	for table, where := range map[string]string{
		"podcasts": "save_mode = 'all' AND check_feed AND folder = ''", "episodes": "podcast_id = 'p'",
		"subscriptions": "podcast_id = 'p'", "old_feeds": "podcast_id = 'p'",
	} {
		var count int64
		if err := db.Table(table).Where(where).Count(&count).Error; err != nil || count != 1 {
			t.Errorf("%s: got %d rows, %v", table, count, err)
		}
	}
	var broken []map[string]any
	if db.Raw("PRAGMA foreign_key_check").Scan(&broken); len(broken) > 0 {
		t.Errorf("got %v", broken)
	}
	if err := db.Exec("DELETE FROM podcasts").Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if db.Table("episodes").Count(&count); count != 0 {
		t.Error("deleting a podcast should still delete its episodes")
	}
}
