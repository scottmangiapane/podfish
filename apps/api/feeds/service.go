// Package feeds reads podcasts' RSS feeds and saves their episodes.
package feeds

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

const (
	batchSize       = 200
	leaseDuration   = 5 * time.Minute
	maxRetryBackoff = 6 * time.Hour
)

type Service struct {
	client       *http.Client
	db           *gorm.DB
	pollInterval time.Duration
}

func NewService(db *gorm.DB, pollInterval time.Duration, client *http.Client) *Service {
	return &Service{client: client, db: db, pollInterval: pollInterval}
}

// Add returns the podcast for a feed, fetching it first if it's new. Invalid
// feeds are never saved.
func (s *Service) Add(ctx context.Context, rss string) (*models.Podcast, error) {
	rss, err := NormalizeURL(rss)
	if err != nil {
		return nil, err
	}

	podcast, err := s.Find(rss)
	if err == nil && (podcast.LastSyncAt != nil || !podcast.CheckFeed) {
		return podcast, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	res, err := fetch(ctx, s.client, rss, "", "")
	if err != nil {
		return nil, err
	}
	if res.movedTo != "" {
		if podcast, err := s.Find(res.movedTo); err == nil && podcast.LastSyncAt != nil {
			return podcast, saveOldFeed(s.db, rss, podcast.PodcastID)
		}
	}
	feed, err := parse(res.body)
	if err != nil {
		return nil, err
	}
	created, err := s.findOrCreate(rss, feed.title)
	if err != nil {
		return nil, err
	}
	if err := s.save(created, res, feed); err != nil {
		return nil, err
	}
	return created, nil
}

// AddLater saves a feed without checking it. The worker fetches it soon after.
func (s *Service) AddLater(rss, title string) (*models.Podcast, error) {
	rss, err := NormalizeURL(rss)
	if err != nil {
		return nil, err
	}
	return s.findOrCreate(rss, title)
}

func (s *Service) findOrCreate(rss, title string) (*models.Podcast, error) {
	if saved, err := s.Find(rss); !errors.Is(err, gorm.ErrRecordNotFound) {
		return saved, err
	}
	podcast := models.Podcast{
		PodcastID:  uuid.NewString(),
		RSS:        rss,
		Title:      title,
		NextSyncAt: database.Now(),
		SaveMode:   models.SaveOff,
		CheckFeed:  true,
	}
	if err := s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&podcast).Error; err != nil {
		return nil, err
	}
	var saved models.Podcast
	if err := s.db.First(&saved, "rss = ?", rss).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

// ClaimDue picks podcasts that need a sync. Claiming pushes back the next sync,
// so no other worker takes the same ones, and a crashed worker's are retried.
func (s *Service) ClaimDue(limit int) ([]models.Podcast, error) {
	now := database.Now()
	var due []models.Podcast
	err := s.db.
		Where("check_feed AND next_sync_at <= ?", now).
		Where("save_mode <> ? OR EXISTS (SELECT 1 FROM subscriptions WHERE subscriptions.podcast_id = podcasts.podcast_id)", models.SaveOff).
		Order("next_sync_at").
		Limit(limit).
		Find(&due).Error
	if err != nil {
		return nil, err
	}

	var claimed []models.Podcast
	for _, podcast := range due {
		result := s.db.Model(&models.Podcast{}).
			Where("podcast_id = ? AND next_sync_at <= ?", podcast.PodcastID, now).
			Update("next_sync_at", now.Add(leaseDuration))
		if result.Error != nil {
			return claimed, result.Error
		}
		if result.RowsAffected == 1 {
			claimed = append(claimed, podcast)
		}
	}
	return claimed, nil
}

func (s *Service) Sync(ctx context.Context, podcast *models.Podcast) error {
	err := s.sync(ctx, podcast)
	if err == nil || ctx.Err() != nil {
		return err
	}

	message := "Failed to sync"
	var feedErr *Error
	if errors.As(err, &feedErr) {
		message = feedErr.Error()
	}
	backoff := min(s.pollInterval<<min(podcast.FailureCount, 10), maxRetryBackoff)
	updateErr := s.db.Model(podcast).Where("rss = ? AND check_feed", podcast.RSS).Updates(map[string]any{
		"failure_count":   podcast.FailureCount + 1,
		"last_sync_error": message,
		"next_sync_at":    database.Now().Add(backoff),
	}).Error
	return errors.Join(err, updateErr)
}

func (s *Service) sync(ctx context.Context, podcast *models.Podcast) error {
	res, err := fetch(ctx, s.client, podcast.RSS, podcast.ETag, podcast.LastModified)
	if err != nil {
		return err
	}
	if res.notModified {
		return s.markSynced(s.db, podcast, res)
	}
	feed, err := parse(res.body)
	if err != nil {
		return err
	}
	return s.save(podcast, res, feed)
}

func (s *Service) save(podcast *models.Podcast, res *response, feed *parsedFeed) error {
	now := database.Now()
	var dated, undated []models.Episode
	for i, episode := range feed.episodes {
		episode.EpisodeID = uuid.NewString()
		episode.InFeed = true
		episode.PodcastID = podcast.PodcastID
		if episode.PublishedAt.IsZero() {
			// These keep the order of the feed, which usually starts with the latest.
			if podcast.LastSyncAt == nil {
				episode.PublishedAt = time.Unix(int64(len(feed.episodes)-i), 0).UTC() // It could be years old.
			} else {
				episode.PublishedAt = now.Add(-time.Duration(i) * time.Microsecond)
			}
			undated = append(undated, episode)
		} else {
			dated = append(dated, episode)
		}
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if isCurrent, err := isCurrent(tx, podcast); err != nil || !isCurrent {
			return err
		}
		if err := updateGUIDs(tx, podcast.PodcastID, feed.episodes); err != nil {
			return err
		}
		// Any that are still there are set back below.
		err := tx.Model(&models.Episode{}).Where("podcast_id = ? AND in_feed", podcast.PodcastID).Update("in_feed", false).Error
		if err != nil {
			return err
		}
		columns := []string{"title", "description", "duration", "audio_url", "image_url", "in_feed"}
		// Undated episodes keep the date they got when they were first seen.
		if err := upsertEpisodes(tx, undated, columns); err != nil {
			return err
		}
		if err := upsertEpisodes(tx, dated, append(columns, "published_at")); err != nil {
			return err
		}
		if feed.title != "" {
			podcast.Title = feed.title
		}
		// What's missing may have been imported.
		podcast.Author = cmp.Or(feed.author, podcast.Author)
		podcast.Description = cmp.Or(feed.description, podcast.Description)
		podcast.ImageURL = cmp.Or(feed.imageURL, podcast.ImageURL)
		return s.markSynced(tx, podcast, res)
	})
}

// isCurrent is false if an admin changed or stopped the feed since the sync started.
func isCurrent(tx *gorm.DB, podcast *models.Podcast) (bool, error) {
	var count int64
	err := tx.Model(&models.Podcast{}).
		Where("podcast_id = ? AND rss = ? AND check_feed", podcast.PodcastID, podcast.RSS).
		Count(&count).Error
	return count > 0, err
}

func (s *Service) markSynced(tx *gorm.DB, podcast *models.Podcast, res *response) error {
	if isCurrent, err := isCurrent(tx, podcast); err != nil || !isCurrent {
		return err
	}
	if err := followMove(tx, podcast, res.movedTo); err != nil {
		return err
	}
	now := database.Now()
	podcast.ETag = res.etag
	podcast.FailureCount = 0
	podcast.LastModified = res.lastModified
	podcast.LastSyncAt = &now
	podcast.LastSyncError = ""
	podcast.NextSyncAt = now.Add(s.pollInterval)
	// Someone may have changed these since the sync started.
	return tx.Omit("save_mode", "save_mode_since", "check_feed", "folder", "cover_path", "cover_from", "cover_tried_at").
		Save(podcast).Error
}

func upsertEpisodes(tx *gorm.DB, episodes []models.Episode, columns []string) error {
	if len(episodes) == 0 {
		return nil
	}
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "podcast_id"}, {Name: "guid"}},
		DoUpdates: clause.AssignmentColumns(columns),
	}).CreateInBatches(&episodes, batchSize).Error
}
