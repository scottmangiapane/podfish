// Package database opens the SQLite database and keeps its tables up to date.
package database

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var embedded embed.FS

var migrations fs.FS = embedded

// Close moves everything into the main database file. Until then, recent changes
// are in a second file, which is easy to miss when making a backup.
func Close(db *gorm.DB) error {
	conn, err := db.DB()
	if err != nil {
		return err
	}
	return conn.Close()
}

func Open(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}
	dsn := "file:" + path +
		"?_busy_timeout=10000&_foreign_keys=1&_journal_mode=WAL&_synchronous=FULL&_txlock=immediate"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		NowFunc: Now,
		Logger: logger.New(log.Default(), logger.Config{
			IgnoreRecordNotFoundError: true,
			LogLevel:                  logger.Warn,
			// Keeps private feed URLs out of the logs.
			ParameterizedQueries: true,
			SlowThreshold:        time.Second,
		}),
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	return db, nil
}

// Now is always UTC, since SQLite compares times as text.
func Now() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }

func migrate(db *gorm.DB) error {
	return db.Connection(func(conn *gorm.DB) error {
		// Otherwise, replacing a table would also delete the rows that refer to it.
		// This has no effect inside of a transaction, so it has to come first.
		if err := conn.Exec("PRAGMA foreign_keys = OFF").Error; err != nil {
			return err
		}
		if err := runMigrations(conn); err != nil {
			return err
		}
		return conn.Exec("PRAGMA foreign_keys = ON").Error
	})
}

func runMigrations(db *gorm.DB) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("CREATE TABLE IF NOT EXISTS migrations (name TEXT PRIMARY KEY)").Error; err != nil {
			return err
		}
		for _, file := range files {
			var count int64
			if err := tx.Table("migrations").Where("name = ?", file).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			sql, err := fs.ReadFile(migrations, file)
			if err != nil {
				return err
			}
			for statement := range strings.SplitSeq(string(sql), ";\n") {
				if strings.TrimSpace(statement) == "" {
					continue
				}
				if err := tx.Exec(statement).Error; err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
			}
			if err := tx.Exec("INSERT INTO migrations (name) VALUES (?)", file).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
