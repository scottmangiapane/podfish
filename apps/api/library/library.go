// Package library saves episodes on the server, so that they can still be played
// after a podcast removes them.
package library

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"

	"podfish/api/covers"
	"podfish/api/database"
	"podfish/api/models"
)

const (
	concurrency  = 2
	maxAttempts  = 5
	tickInterval = 15 * time.Second
)

type Library struct {
	client  *http.Client
	covers  *covers.Store
	db      *gorm.DB
	dir     string
	minFree uint64
	wake    chan struct{}

	mu     sync.Mutex
	active map[string]bool

	details details
}

func New(db *gorm.DB, dir string, client *http.Client, store *covers.Store) *Library {
	// Large files take a while, so stalled downloads are stopped another way.
	downloads := *client
	downloads.Timeout = 0
	return &Library{
		active:  map[string]bool{},
		client:  &downloads,
		covers:  store,
		db:      db,
		dir:     dir,
		minFree: 5 << 30,
		wake:    make(chan struct{}, 1),
		details: newDetails(),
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
	wg.Go(func() { l.keepDetails(ctx) })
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
		AND episodes.audio_url <> '' -- Imported episodes may not have one.
		AND NOT EXISTS (SELECT 1 FROM saved_episodes WHERE saved_episodes.episode_id = episodes.episode_id)
		ON CONFLICT DO NOTHING`, database.Now(), models.SaveAll, models.SaveNew).Error
}

// savedEpisodes also has the rest of what we know about each episode.
func savedEpisodes(db *gorm.DB) *gorm.DB {
	return db.Table("saved_episodes").
		Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id")
}

type job struct {
	models.SavedEpisode
	AudioURL    string
	PodcastID   string
	PublishedAt time.Time
	Title       string
}

func (l *Library) next() (*job, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var jobs []job
	err := savedEpisodes(l.db).
		Select("saved_episodes.*, episodes.audio_url, episodes.podcast_id, episodes.published_at, episodes.title").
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
	if err != nil && ctx.Err() != nil {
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
		if saved.Path != job.Path {
			l.removeFiles(saved.Path)
		}
		return
	}
	switch {
	case result.RowsAffected == 0: // Someone canceled it in the meantime.
		l.removeFiles(saved.Path)
	case job.Path != "" && job.Path != saved.Path:
		l.removeFiles(job.Path)
	}
	l.changed(job.PodcastID)
}
