package worker

import (
	"context"
	"log"
	"time"

	"podfish/api/covers"
	"podfish/api/directory"
)

const discoverInterval = 24 * time.Hour

// PrepareDiscover keeps the covers of popular podcasts ready. It only does one at
// a time, so that covers someone is waiting for go first.
func PrepareDiscover(ctx context.Context, dir *directory.Directory, store *covers.Store) {
	ticker := time.NewTicker(discoverInterval)
	defer ticker.Stop()
	for {
		urls, err := dir.PopularCovers(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Unable to prepare covers for Discover: %v", err)
		}
		for _, url := range urls {
			if ctx.Err() != nil {
				return
			}
			store.Get(ctx, url, covers.Small) // Failures are logged, and the app can do without.
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
