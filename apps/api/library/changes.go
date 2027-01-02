package library

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

const ofPodcast = "episode_id IN (SELECT episode_id FROM episodes WHERE podcast_id = ?)"

// Request downloads an episode, again if there's already a file. That one is kept
// until the new one is complete.
func (l *Library) Request(episodeID string) error {
	now := database.Now()
	err := l.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "episode_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"is_manual", "next_attempt_at", "attempts", "error"}),
	}).Create(&models.SavedEpisode{EpisodeID: episodeID, IsManual: true, NextAttemptAt: &now}).Error
	l.notify()
	return err
}

// Remove deletes an episode's file or cancels its download. The row stays, so that
// the podcast's setting doesn't bring it back until someone chooses to save all again.
func (l *Library) Remove(episodeID string) error {
	var saved struct {
		models.SavedEpisode
		PodcastID string
	}
	err := l.db.Table("saved_episodes").Select("saved_episodes.*, episodes.podcast_id").
		Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id").
		Where("saved_episodes.episode_id = ?", episodeID).
		Find(&saved).Error
	if err != nil || saved.EpisodeID == "" {
		return err
	}
	err = l.db.Model(&models.SavedEpisode{}).Where("episode_id = ?", episodeID).Updates(map[string]any{
		"attempts": 0, "error": "", "next_attempt_at": nil, "path": "", "size": 0, "image_path": "", "image_tried_at": nil,
	}).Error
	if err != nil {
		return err
	}
	l.removeFiles(saved.Path)
	l.changed(saved.PodcastID)
	return l.removeUnusedImage(saved.ImagePath)
}

// SetMode chooses what's saved from now on. It never deletes any files.
func (l *Library) SetMode(podcastID, mode string) error {
	err := l.db.Transaction(func(tx *gorm.DB) error {
		var podcast models.Podcast
		if err := tx.First(&podcast, "podcast_id = ?", podcastID).Error; err != nil || podcast.SaveMode == mode {
			return err
		}
		err := tx.Model(&podcast).Updates(map[string]any{"save_mode": mode, "save_mode_since": database.Now()}).Error
		if err != nil {
			return err
		}
		if mode == models.SaveAll {
			// Includes those that were deleted or given up on before.
			return tx.Delete(&models.SavedEpisode{}, "path = '' AND next_attempt_at IS NULL AND "+ofPodcast, podcastID).Error
		}
		// Those that the old setting added, but haven't been saved yet.
		return tx.Delete(&models.SavedEpisode{},
			"path = '' AND NOT is_manual AND "+ofPodcast, podcastID).Error
	})
	l.notify()
	return err
}

// Retry gives failed episodes of a podcast another chance.
func (l *Library) Retry(podcastID string) error {
	err := l.db.Model(&models.SavedEpisode{}).
		Where("error <> '' AND "+ofPodcast, podcastID).
		Updates(map[string]any{"attempts": 0, "error": "", "next_attempt_at": database.Now()}).Error
	l.notify()
	return err
}

// RemovePodcast stops saving a podcast and deletes all of its files.
func (l *Library) RemovePodcast(podcastID string) error {
	var paths, images []string
	err := l.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.Podcast{}).Where("podcast_id = ?", podcastID).Update("save_mode", models.SaveOff).Error
		if err != nil {
			return err
		}
		saved := tx.Model(&models.SavedEpisode{}).Where("path <> '' AND "+ofPodcast, podcastID)
		if err := saved.Session(&gorm.Session{}).Pluck("path", &paths).Error; err != nil {
			return err
		}
		if err := saved.Session(&gorm.Session{}).Where("image_path NOT IN (SELECT cover_path FROM podcasts)").Distinct().Pluck("image_path", &images).Error; err != nil {
			return err
		}
		return tx.Delete(&models.SavedEpisode{}, ofPodcast, podcastID).Error
	})
	if err != nil {
		return err
	}
	l.removeFiles(append(images, paths...)...)
	l.changed(podcastID)
	return nil
}
