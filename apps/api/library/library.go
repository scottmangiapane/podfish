// Package library saves episodes on the server, so that they can still be played
// after a podcast removes them.
package library

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

const (
	concurrency  = 2
	maxAttempts  = 5
	tickInterval = 15 * time.Second

	marker        = ".podfish"
	partialSuffix = ".part"
)

// Problem is something an admin has to fix before anything else can be saved.
type Problem struct{ message string }

func (p *Problem) Error() string { return p.message }

var (
	errFull       = &Problem{"The disk is almost full, so nothing else is being saved."}
	errMissing    = &Problem{"The folder for saved episodes is empty, but it shouldn't be. Is its drive connected?"}
	errUnwritable = &Problem{"The server can't write to the folder for saved episodes. With Docker, it has to belong to user 1000."}
)

type Library struct {
	client  *http.Client
	db      *gorm.DB
	dir     string
	minFree uint64
	wake    chan struct{}

	mu     sync.Mutex
	active map[string]bool
}

func New(db *gorm.DB, dir string, client *http.Client) *Library {
	// Large files take a while, so stalled downloads are stopped another way.
	downloads := *client
	downloads.Timeout = 0
	return &Library{
		active:  map[string]bool{},
		client:  &downloads,
		db:      db,
		dir:     dir,
		minFree: 5 << 30,
		wake:    make(chan struct{}, 1),
	}
}

// Run downloads whatever is waiting until the context is canceled.
func (l *Library) Run(ctx context.Context) {
	l.deletePartials()
	slots := make(chan struct{}, concurrency)
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		if err := l.addAutomatic(); err != nil {
			log.Printf("Error finding episodes to save: %v", err)
		}
		l.startWaiting(ctx, slots, &wg)
		select {
		case <-ctx.Done():
			return
		case <-l.wake:
		case <-ticker.C:
		}
	}
}

func (l *Library) startWaiting(ctx context.Context, slots chan struct{}, wg *sync.WaitGroup) {
	for {
		select {
		case <-ctx.Done():
			return
		case slots <- struct{}{}:
		}
		job, err := l.next()
		if err != nil {
			log.Printf("Error finding an episode to save: %v", err)
		}
		if err == nil && job != nil && l.Check() == nil {
			wg.Go(func() {
				defer func() { <-slots }()
				defer l.notify()
				defer l.release(job.EpisodeID)
				l.save(ctx, job)
			})
			continue
		}
		if job != nil {
			l.release(job.EpisodeID)
		}
		<-slots
		return
	}
}

// addAutomatic follows the setting of each podcast.
func (l *Library) addAutomatic() error {
	return l.db.Exec(`
		INSERT INTO saved_episodes (episode_id, is_manual, next_attempt_at, attempts, error, path, content_type, size)
		SELECT episodes.episode_id, FALSE, ?, 0, '', '', '', 0
		FROM podcasts JOIN episodes ON episodes.podcast_id = podcasts.podcast_id
		WHERE (podcasts.save_mode = ? OR (podcasts.save_mode = ? AND episodes.created_at >= podcasts.save_mode_since
			-- Feeds sometimes add old episodes again, or haven't been checked for the first time yet.
			AND julianday(episodes.published_at) >= julianday(podcasts.save_mode_since) - 7))
		AND NOT EXISTS (SELECT 1 FROM saved_episodes WHERE saved_episodes.episode_id = episodes.episode_id)
		ON CONFLICT DO NOTHING`, database.Now(), models.SaveAll, models.SaveNew).Error
}

type job struct {
	models.SavedEpisode
	AudioURL     string
	PodcastTitle string
	PublishedAt  time.Time
	Title        string
}

func (l *Library) next() (*job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var jobs []job
	err := l.db.Table("saved_episodes").
		Select("saved_episodes.*, episodes.audio_url, episodes.published_at, episodes.title, podcasts.title AS podcast_title").
		Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id").
		Joins("JOIN podcasts ON podcasts.podcast_id = episodes.podcast_id").
		Where("saved_episodes.next_attempt_at <= ?", database.Now()).
		Order("saved_episodes.is_manual DESC, episodes.published_at DESC").
		Limit(concurrency + 1).
		Find(&jobs).Error
	if err != nil {
		return nil, err
	}
	for _, job := range jobs {
		if !l.active[job.EpisodeID] {
			l.active[job.EpisodeID] = true
			return &job, nil
		}
	}
	return nil, nil
}

func (l *Library) release(episodeID string) {
	l.mu.Lock()
	delete(l.active, episodeID)
	l.mu.Unlock()
}

func (l *Library) notify() {
	select {
	case l.wake <- struct{}{}:
	default:
	}
}

func (l *Library) save(ctx context.Context, job *job) {
	saved, err := l.download(ctx, job)
	if ctx.Err() != nil {
		return // Continues after a restart.
	}

	waiting := l.db.Model(&models.SavedEpisode{}).
		Where("episode_id = ? AND next_attempt_at IS NOT NULL", job.EpisodeID)
	if err != nil {
		attempts := job.Attempts
		var problem *Problem
		if !errors.As(err, &problem) { // Problems aren't the episode's fault, so it doesn't run out of attempts.
			attempts++
		}
		var next *time.Time
		if attempts < maxAttempts {
			// After 10 minutes, 40 minutes, about 3 hours, and about 11 hours.
			at := database.Now().Add(10 * time.Minute << (2 * job.Attempts))
			next = &at
		}
		updates := map[string]any{"attempts": attempts, "error": err.Error(), "next_attempt_at": next}
		if err := waiting.Updates(updates).Error; err != nil {
			log.Printf("Error updating a saved episode: %v", err)
		}
		return
	}

	result := waiting.Updates(map[string]any{
		"attempts": 0, "content_type": saved.ContentType, "error": "", "next_attempt_at": nil,
		"path": saved.Path, "saved_at": database.Now(), "size": saved.Size,
	})
	if result.Error != nil {
		log.Printf("Error updating a saved episode: %v", result.Error)
		return
	}
	switch {
	case result.RowsAffected == 0: // Someone canceled it in the meantime.
		l.removeFiles(saved.Path)
	case job.Path != "" && job.Path != saved.Path:
		l.removeFiles(job.Path)
	}
}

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
	var saved models.SavedEpisode
	if err := l.db.Find(&saved, "episode_id = ?", episodeID).Error; err != nil || saved.EpisodeID == "" {
		return err
	}
	err := l.db.Model(&models.SavedEpisode{}).Where("episode_id = ?", episodeID).Updates(map[string]any{
		"attempts": 0, "error": "", "next_attempt_at": nil, "path": "", "size": 0,
	}).Error
	if err != nil {
		return err
	}
	l.removeFiles(saved.Path)
	return nil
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

const ofPodcast = "episode_id IN (SELECT episode_id FROM episodes WHERE podcast_id = ?)"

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
	var paths []string
	err := l.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.Podcast{}).Where("podcast_id = ?", podcastID).Update("save_mode", models.SaveOff).Error
		if err != nil {
			return err
		}
		saved := tx.Model(&models.SavedEpisode{}).Where("path <> '' AND "+ofPodcast, podcastID)
		if err := saved.Pluck("path", &paths).Error; err != nil {
			return err
		}
		return tx.Delete(&models.SavedEpisode{}, ofPodcast, podcastID).Error
	})
	if err != nil {
		return err
	}
	l.removeFiles(paths...)
	return nil
}

// Open returns an episode's file, or an error that matches os.ErrNotExist.
func (l *Library) Open(saved models.SavedEpisode) (*os.File, error) {
	if saved.Path == "" {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Open(saved.Path)
}

// Check returns what's stopping episodes from being saved, if anything.
func (l *Library) Check() *Problem {
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return errUnwritable
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return errUnwritable
	}
	defer root.Close()

	// If a drive isn't connected, its folder is often still there, but empty. Saving
	// to it would fill up another drive instead.
	if _, err := root.Stat(marker); errors.Is(err, os.ErrNotExist) && l.isEmpty() {
		var count int64
		if err := l.db.Model(&models.SavedEpisode{}).Where("path <> ''").Count(&count).Error; err != nil || count > 0 {
			return errMissing
		}
	}
	file, err := root.Create(marker)
	if err != nil {
		return errUnwritable
	}
	_, err = fmt.Fprintln(file, "Podfish uses this file to check that the drive is connected.")
	if errors.Join(err, file.Close()) != nil {
		return errUnwritable
	}
	if free, err := l.Free(); err == nil && free < l.minFree {
		return errFull
	}
	return nil
}

// isEmpty ignores hidden files. The marker is one too, so it's easily left behind
// when someone moves everything to another folder.
func (l *Library) isEmpty() bool {
	entries, err := os.ReadDir(l.dir)
	return err != nil || !slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		return !strings.HasPrefix(entry.Name(), ".")
	})
}

func (l *Library) removeFiles(paths ...string) {
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		log.Printf("Error opening the podcasts folder: %v", err)
		return
	}
	defer root.Close()
	for _, name := range paths {
		if name == "" {
			continue
		}
		if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("Error deleting a saved episode: %v", err)
		}
		root.Remove(path.Dir(name)) // This only works once it's empty.
	}
}

// deletePartials cleans up after a crash.
func (l *Library) deletePartials() {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), marker) && strings.HasSuffix(entry.Name(), partialSuffix) {
			l.removeFiles(entry.Name())
		}
	}
}
