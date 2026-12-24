// Package testdb gives each test its own empty database.
package testdb

import (
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"podcastapp/api/database"
)

func Open(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return db
}
