// Package covers keeps our own copies of cover images. The originals are often
// several megabytes, and loading them would tell their hosts who is listening.
package covers

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

const (
	concurrency = 4
	jpegQuality = 80
	maxFileSize = 100 * 1024 * 1024 // Some podcasts really have covers this big.
	maxPixels   = 5120 * 5120       // Decoding takes up to 8 bytes for each.

	keepUnused  = 30 * 24 * time.Hour
	retryAfter  = time.Hour
	touchPeriod = 24 * time.Hour
)

// Size is the longest side of a copy, in pixels.
type Size int

const (
	Small Size = 600
	Large Size = 1200
)

var ErrUnavailable = errors.New("cover is unavailable")

type Store struct {
	client *http.Client
	db     *gorm.DB
	dir    string
	group  singleflight.Group
	// Shrinking can take a lot of memory, so it only happens one at a time.
	shrinking sync.Mutex
	slots     chan struct{}
	versions  sync.Map // of covers that have changed, by URL
}

func NewStore(db *gorm.DB, dir string, client *http.Client) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create cover directory: %w", err)
	}
	store := &Store{client: client, db: db, dir: dir, slots: make(chan struct{}, concurrency)}
	if err := store.loadVersions(); err != nil {
		return nil, fmt.Errorf("failed to load cover versions: %w", err)
	}
	return store, nil
}

// Get returns the path of our copy of an image, making it first if needed.
func (s *Store) Get(ctx context.Context, url string, size Size) (string, error) {
	if url == "" {
		return "", ErrUnavailable
	}
	path := s.path(url, size)
	if done, err := check(path); done {
		if err == nil {
			s.recheckIfDue(url)
		}
		return path, err
	}

	// Others may be waiting for the same cover, so it's made even if this request is canceled.
	result := s.group.DoChan(path, func() (any, error) {
		s.slots <- struct{}{}
		defer func() { <-s.slots }()
		if done, err := check(path); done {
			return nil, err
		}
		data, err := s.create(url, size)
		if err != nil {
			log.Printf("Unable to copy a cover from %s: %v", host(url), err)
			// An empty file stands for a failure, so that it isn't retried right away.
			return nil, errors.Join(ErrUnavailable, err, s.write(path, nil))
		}
		return nil, s.write(path, data)
	})
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-result:
		return path, res.Err
	}
}

func (s *Store) path(url string, size Size) string {
	return filepath.Join(s.dir, fmt.Sprintf("%x-%d.jpg", sha256.Sum256([]byte(url)), size))
}

// check reports whether there's nothing left to do for a cover.
func check(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, nil
	}
	age := time.Since(info.ModTime())
	if info.Size() == 0 {
		return age < retryAfter, ErrUnavailable
	}
	if age > touchPeriod {
		now := time.Now()
		os.Chtimes(path, now, now) // DeleteUnused goes by this.
	}
	return true, nil
}

func (s *Store) create(url string, size Size) ([]byte, error) {
	file, cover, err := s.download(url, nil)
	if err != nil {
		return nil, err
	}
	defer discard(file)
	data, err := s.shrink(file, size)
	if err != nil {
		return nil, err
	}
	// If we already have the other size, that one still has to be compared with the original.
	return data, s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(cover).Error
}

// download returns a temporary file, since keeping several images in memory at
// once could take a lot of it. If there's a previous version, it returns
// errNotModified unless there's a newer one.
func (s *Store) download(url string, previous *models.Cover) (_ *os.File, _ *models.Cover, err error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, errors.New("image address is invalid")
	}
	if previous != nil && previous.ETag != "" {
		req.Header.Set("If-None-Match", previous.ETag)
	}
	if previous != nil && previous.LastModified != "" {
		req.Header.Set("If-Modified-Since", previous.LastModified)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, nil, errors.New("unable to reach image") // The original error has the URL, which may be private.
	}
	defer res.Body.Close()
	if previous != nil && res.StatusCode == http.StatusNotModified {
		return nil, nil, errNotModified
	}
	if res.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("image responded with HTTP %d", res.StatusCode)
	}

	file, err := os.CreateTemp(s.dir, "new-*")
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if err != nil {
			discard(file)
		}
	}()
	length, err := io.Copy(file, io.LimitReader(res.Body, maxFileSize+1))
	if err != nil {
		return nil, nil, errors.New("unable to download image")
	}
	if length > maxFileSize {
		return nil, nil, errors.New("image file is too large")
	}
	return file, &models.Cover{
		URL:          url,
		ETag:         res.Header.Get("ETag"),
		LastModified: res.Header.Get("Last-Modified"),
		CheckedAt:    database.Now(),
	}, nil
}

func discard(file *os.File) {
	file.Close()
	os.Remove(file.Name())
}

func (s *Store) shrink(file io.ReadSeeker, size Size) ([]byte, error) {
	s.shrinking.Lock()
	defer s.shrinking.Unlock()
	return shrink(file, size)
}

// host is all that's logged about a cover, since the rest of its URL may be private.
func host(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return "an invalid address"
	}
	return parsed.Hostname()
}

// write uses a temporary file so that nobody can read a half-written cover.
func (s *Store) write(path string, data []byte) error {
	file, err := os.CreateTemp(s.dir, "new-*")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}

// DeleteUnused removes covers that nobody has looked at in a while, except for
// those of saved episodes. Their originals may be gone.
func (s *Store) DeleteUnused() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	saved, err := s.saved()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.IsDir() || time.Since(info.ModTime()) < keepUnused || saved[entry.Name()] {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	// Those that have changed are kept, so that apps never go back to an old copy.
	return s.db.Delete(&models.Cover{}, "version = 0 AND checked_at < ?", database.Now().Add(-keepUnused)).Error
}
