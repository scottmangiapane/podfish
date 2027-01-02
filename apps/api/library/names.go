package library

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"podfish/api/models"
)

const shortIDLength = 8

// withID keeps names apart, and makes it clear which one is which.
func withID(name, id string) string {
	return fmt.Sprintf("%s [%s]", cleanName(name), id[:min(len(id), shortIDLength)])
}

// folder returns where a podcast's files go. It's chosen once, so that they stay
// together even if the podcast changes its title.
func (l *Library) folder(podcastID string) (string, error) {
	var folder string
	err := l.db.Transaction(func(tx *gorm.DB) error {
		var podcast models.Podcast
		if err := tx.First(&podcast, "podcast_id = ?", podcastID).Error; err != nil {
			return err
		}
		if folder = podcast.Folder; folder != "" {
			return nil
		}
		var err error
		if folder, err = oldFolder(tx, podcastID); err != nil {
			return err
		}
		if folder == "" {
			folder = withID(podcast.Title, podcastID)
			var count int64
			if err := tx.Model(&models.Podcast{}).Where("folder = ?", folder).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				folder = fmt.Sprintf("%s [%s]", cleanName(podcast.Title), podcastID)
			}
		}
		return tx.Model(&podcast).Update("folder", folder).Error
	})
	return folder, err
}

// oldFolder finds the one from before podcasts had their own, which went by title.
// It can't be used if it's shared with another podcast.
func oldFolder(tx *gorm.DB, podcastID string) (string, error) {
	var saved []struct{ Path, PodcastID string }
	err := tx.Table("saved_episodes").
		Select("saved_episodes.path, episodes.podcast_id").
		Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id").
		Where("saved_episodes.path <> ''").
		Find(&saved).Error
	if err != nil {
		return "", err
	}
	folder := ""
	for _, episode := range saved {
		if episode.PodcastID != podcastID {
			continue
		}
		if folder != "" && folder != path.Dir(episode.Path) {
			return "", nil
		}
		folder = path.Dir(episode.Path)
	}
	for _, episode := range saved {
		if episode.PodcastID != podcastID && path.Dir(episode.Path) == folder {
			return "", nil
		}
	}
	return folder, nil
}

// audioName is readable, and starts with the date so that files are in order.
func audioName(folder, episodeID, title string, publishedAt time.Time) string {
	name := withID(title, episodeID)
	if isKnown(publishedAt) {
		name = publishedAt.Format(time.DateOnly) + " " + name
	}
	return path.Join(folder, name)
}

// isKnown is false for episodes without a date, which are in 1970 to keep their order.
func isKnown(publishedAt time.Time) bool { return publishedAt.Year() > 1970 }

// reserveName finds a name that isn't in use, and creates an empty file there so
// that nothing else takes it. The current file, if any, can be replaced.
func reserveName(root *os.Root, base, extension, current string) (string, error) {
	if err := root.MkdirAll(path.Dir(base), 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		name := base + extension
		if i > 1 {
			name = fmt.Sprintf("%s (%d)%s", base, i, extension)
		}
		if name == current {
			return name, nil // Replaces the old copy.
		}
		file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return name, file.Close()
	}
}

// cleanName makes a title from a feed safe to use as a file name, including on
// network drives that are shared with Windows.
func cleanName(title string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`/\:|`, r):
			return '-'
		case strings.ContainsRune(`*?"<>`, r):
			return -1
		case r == utf8.RuneError, unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, title)
	name = strings.Join(strings.Fields(name), " ")
	for len(name) > maxNameBytes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	// Names that start with a dot are hidden or refer to other folders.
	if name = strings.Trim(name, ". "); name == "" {
		return "Untitled"
	}
	return name
}
