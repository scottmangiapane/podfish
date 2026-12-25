package database

import (
	"os"
	"path/filepath"
	"testing"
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
