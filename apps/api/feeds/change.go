package feeds

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/models"
)

var (
	errRollback = errors.New("nothing should be saved")
	// ErrDuplicateSaved protects files that may not be available anymore.
	ErrDuplicateSaved = errors.New("the other podcast has episodes that are saved on the server, or are about to be")
)

// Change is a new address for a podcast's feed, such as when someone subscribes to
// it again and gets a different private link.
type Change struct {
	Podcast   models.Podcast
	RSS       string
	Title     string          // in the new feed
	Episodes  int             // in the new feed
	Matched   int             // that we already have
	Missing   int             // that we have, but the new feed doesn't
	Duplicate *models.Podcast // that already has the address, and will be deleted
}

// PrepareChange reads the new feed without changing anything.
func (s *Service) PrepareChange(ctx context.Context, podcast models.Podcast, rss string) (*Change, error) {
	rss, err := NormalizeURL(rss)
	if err != nil {
		return nil, err
	}
	change := &Change{Podcast: podcast, RSS: rss}
	other, err := s.Find(rss)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && other.PodcastID != podcast.PodcastID {
		change.Duplicate = other
		if err := checkUnsaved(s.db, other.PodcastID); err != nil {
			return change, err
		}
	}

	res, err := fetch(ctx, s.client, rss, "", "")
	if err != nil {
		return nil, err
	}
	feed, err := parse(res.body)
	if err != nil {
		return nil, err
	}
	change.Title, change.Episodes = feed.title, len(feed.episodes)
	guids := map[string]bool{}
	for _, episode := range feed.episodes {
		guids[episode.GUID] = true
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := updateGUIDs(tx, podcast.PodcastID, feed.episodes); err != nil {
			return err
		}
		var saved []string
		if err := tx.Model(&models.Episode{}).Where("podcast_id = ?", podcast.PodcastID).Pluck("guid", &saved).Error; err != nil {
			return err
		}
		for _, guid := range saved {
			if guids[guid] {
				change.Matched++
			} else {
				change.Missing++
			}
		}
		return errRollback
	})
	if !errors.Is(err, errRollback) {
		return nil, err
	}
	return change, nil
}

// ApplyChange switches to the new feed, which is checked soon after. Subscribers
// of a duplicate move over, but what they listened to there is lost.
func (s *Service) ApplyChange(change *Change) error {
	podcast := change.Podcast
	return s.db.Transaction(func(tx *gorm.DB) error {
		if change.Duplicate != nil {
			if err := replace(tx, change.Duplicate.PodcastID, podcast.PodcastID); err != nil {
				return err
			}
		}
		if err := tx.Delete(&oldFeed{}, "rss = ?", change.RSS).Error; err != nil {
			return err
		}
		if podcast.RSS != "" && podcast.RSS != change.RSS {
			if err := saveOldFeed(tx, podcast.RSS, podcast.PodcastID); err != nil {
				return err
			}
		}
		return tx.Model(&podcast).Updates(map[string]any{
			"rss": change.RSS, "check_feed": true, "etag": "", "last_modified": "", "failure_count": 0,
			"last_sync_error": "", "moved_to": "", "moved_since": nil, "next_sync_at": database.Now(),
		}).Error
	})
}

func replace(tx *gorm.DB, oldID, newID string) error {
	if err := checkUnsaved(tx, oldID); err != nil {
		return err
	}
	for _, statement := range []string{
		`INSERT INTO subscriptions (user_id, podcast_id, hide_new, created_at)
			SELECT user_id, @new, hide_new, created_at FROM subscriptions WHERE podcast_id = @old ON CONFLICT DO NOTHING`,
		`UPDATE old_feeds SET podcast_id = @new WHERE podcast_id = @old`,
		// Tells apps that their queues have changed.
		`UPDATE users SET queue_version = queue_version + 1 WHERE user_id IN (SELECT queue_items.user_id FROM queue_items
			JOIN episodes ON episodes.episode_id = queue_items.episode_id WHERE episodes.podcast_id = @old)`,
		`DELETE FROM podcasts WHERE podcast_id = @old`, // And everything that belongs to it.
	} {
		if err := tx.Exec(statement, map[string]any{"new": newID, "old": oldID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func checkUnsaved(db *gorm.DB, podcastID string) error {
	var count int64
	err := db.Raw(`SELECT COUNT(*) FROM podcasts WHERE podcast_id = ? AND (save_mode <> ? OR EXISTS (SELECT 1 FROM episodes
		JOIN saved_episodes ON saved_episodes.episode_id = episodes.episode_id
		WHERE episodes.podcast_id = podcasts.podcast_id AND (path <> '' OR next_attempt_at IS NOT NULL)))`,
		podcastID, models.SaveOff).Scan(&count).Error
	if err == nil && count > 0 {
		return ErrDuplicateSaved
	}
	return err
}

// SetCheck starts or stops checking a feed for new episodes.
func (s *Service) SetCheck(podcastID string, check bool) *gorm.DB {
	query := s.db.Model(&models.Podcast{}).Where("podcast_id = ?", podcastID)
	updates := map[string]any{"check_feed": check, "failure_count": 0, "last_sync_error": ""}
	if check {
		query = query.Where("rss <> ''")
		updates["next_sync_at"] = database.Now()
	}
	return query.Updates(updates)
}
