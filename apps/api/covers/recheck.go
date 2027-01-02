package covers

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"podfish/api/database"
	"podfish/api/models"
)

const recheckAfter = 7 * 24 * time.Hour

var errNotModified = errors.New("image hasn't changed")

// Address is what apps know a cover by. It changes along with the image, even if
// the URL doesn't, so that they replace their own copy.
func (s *Store) Address(url string) string {
	if version, ok := s.versions.Load(url); ok {
		return fmt.Sprintf("%s#%d", url, version)
	}
	return url
}

// ETag lets browsers ask us the same thing.
func (s *Store) ETag(url string, size Size) string {
	return fmt.Sprintf(`"%x-%d"`, sha256.Sum256([]byte(s.Address(url))), size)
}

func (s *Store) loadVersions() error {
	var changed []models.Cover
	if err := s.db.Find(&changed, "version > 0").Error; err != nil {
		return err
	}
	for _, cover := range changed {
		s.versions.Store(cover.URL, cover.Version)
	}
	return nil
}

// recheckIfDue looks for a new image in the background. Until it's ready, or if
// anything goes wrong, we keep using the one we have.
func (s *Store) recheckIfDue(url string) {
	if strings.HasPrefix(url, importedPrefix) {
		return
	}
	cover := models.Cover{URL: url}
	if err := s.db.Limit(1).Find(&cover, "url = ?", url).Error; err != nil {
		log.Printf("Error checking the age of a cover: %v", err)
		return
	}
	if time.Since(cover.CheckedAt) < recheckAfter {
		return
	}
	s.group.DoChan("recheck "+url, func() (any, error) {
		s.slots <- struct{}{}
		defer func() { <-s.slots }()
		if err := s.recheck(&cover); err != nil && !errors.Is(err, errNotModified) {
			log.Printf("Unable to recheck a cover from %s: %v", host(url), err)
		}
		cover.CheckedAt = database.Now() // Even if it failed, so that broken ones aren't tried all the time.
		if err := s.db.Save(&cover).Error; err != nil {
			log.Printf("Error saving when a cover was checked: %v", err)
		}
		return nil, nil
	})
}

func (s *Store) recheck(cover *models.Cover) error {
	file, latest, err := s.download(cover.URL, cover)
	if err != nil {
		return err
	}
	defer discard(file)

	hasChanged := false
	for _, size := range []Size{Small, Large} {
		path := s.path(cover.URL, size)
		current, err := os.ReadFile(path)
		if err != nil || len(current) == 0 {
			continue // Nobody has needed this size.
		}
		data, err := s.shrink(file, size)
		if err != nil {
			return err
		}
		// Some servers send everything again even if it's the same.
		if bytes.Equal(current, data) {
			continue
		}
		if err := s.write(path, data); err != nil {
			return err
		}
		hasChanged = true
	}
	cover.ETag, cover.LastModified = latest.ETag, latest.LastModified
	if hasChanged {
		cover.Version++
		s.versions.Store(cover.URL, cover.Version)
	}
	return nil
}
