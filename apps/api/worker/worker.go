package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"

	"podcastapp/api/database"
	"podcastapp/api/feeds"
	"podcastapp/api/models"
)

const (
	concurrency  = 4
	tickInterval = 15 * time.Second
)

func Run(ctx context.Context, db *gorm.DB, service *feeds.Service) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		SyncDue(ctx, service)
		deleteExpired(db)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// SyncDue keeps going until every podcast that needs a sync has had one.
func SyncDue(ctx context.Context, service *feeds.Service) {
	for ctx.Err() == nil {
		podcasts, err := service.ClaimDue(concurrency)
		if err != nil {
			log.Printf("Error claiming podcasts to sync: %v", err)
			return
		}
		if len(podcasts) == 0 {
			return
		}
		var wg sync.WaitGroup
		for _, podcast := range podcasts {
			wg.Go(func() {
				if err := service.Sync(ctx, &podcast); err != nil {
					log.Printf("Error syncing podcast %v: %v", podcast.PodcastID, err)
				}
			})
		}
		wg.Wait()
	}
}

func deleteExpired(db *gorm.DB) {
	now := database.Now()
	if err := db.Delete(&models.Session{}, "expires_at <= ?", now).Error; err != nil {
		log.Printf("Error deleting expired sessions: %v", err)
	}
	if err := db.Delete(&models.Link{}, "expires_at <= ?", now).Error; err != nil {
		log.Printf("Error deleting expired links: %v", err)
	}
}
