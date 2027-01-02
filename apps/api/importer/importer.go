// Package importer adds podcasts from archives, which docs/archives.md explains.
// Once that's done, nothing sets them apart from ones that we saved ourselves.
package importer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"

	"podfish/api/archive"
	"podfish/api/covers"
	"podfish/api/feeds"
	"podfish/api/library"
	"podfish/api/models"
)

const maxArchiveSize = 100 << 20

type Importer struct {
	Covers  *covers.Store
	DB      *gorm.DB
	Feeds   *feeds.Service
	Library *library.Library
}

// Plan is what importing a folder would do. It can't be used if there are problems.
type Plan struct {
	Folder   string
	Title    string
	Podcast  *models.Podcast // nil if it's new
	Episodes []Episode
	Notes    []string // worth checking
	Problems []string

	archive *archive.Archive
	rss     string
	check   bool
	size    int64
}

type Episode struct {
	archive.Episode
	Match       *models.Episode // nil if it's new
	Skip        string          // why there's nothing to do, if so
	publishedAt time.Time
}

func (p *Plan) problem(format string, args ...any) {
	p.Problems = append(p.Problems, fmt.Sprintf(format, args...))
}

func (p *Plan) note(format string, args ...any) {
	p.Notes = append(p.Notes, fmt.Sprintf(format, args...))
}

// FindFolders returns a folder if it's an archive, or the ones inside of it that are.
func FindFolders(folder string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(folder, archive.FileName)); err == nil {
		return []string{folder}, nil
	}
	found, err := filepath.Glob(filepath.Join(escapeGlob(folder), "*", archive.FileName))
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("there's no %s in %s or in any folder inside of it", archive.FileName, folder)
	}
	for i := range found {
		found[i] = filepath.Dir(found[i])
	}
	return found, nil
}

func escapeGlob(path string) string {
	var escaped []rune
	for _, r := range path {
		if r == '*' || r == '?' || r == '[' || r == '\\' {
			escaped = append(escaped, '\\')
		}
		escaped = append(escaped, r)
	}
	return string(escaped)
}

// Plan looks at a folder without changing anything.
func (i *Importer) Plan(ctx context.Context, folder string) (*Plan, error) {
	plan := &Plan{Folder: folder}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, err := readFile(root, archive.FileName)
	if err != nil {
		return nil, err
	}
	if plan.archive, err = archive.Decode(data); err != nil {
		plan.problem("%v", err)
		return plan, nil
	}
	plan.checkPodcast(root)
	plan.checkEpisodes(root)
	if len(plan.Problems) > 0 {
		return plan, nil // The rest would only be confusing.
	}

	known, err := i.findPodcast(ctx, plan)
	if err != nil || len(plan.Problems) > 0 {
		return plan, err
	}
	plan.match(known)
	if err := i.skip(root, plan); err != nil {
		return nil, err
	}
	if err := i.Library.CheckSpace(plan.size); err != nil {
		plan.problem("%v", err)
	}
	return plan, nil
}

// findPodcast also returns the episodes that we know, or would after adding it.
func (i *Importer) findPodcast(ctx context.Context, plan *Plan) ([]models.Episode, error) {
	if plan.rss != "" {
		podcast, err := i.Feeds.Find(plan.rss)
		if err == nil {
			plan.Podcast = podcast
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	} else {
		var found []models.Podcast
		if err := i.DB.Find(&found, "rss = '' AND LOWER(title) = LOWER(?)", plan.Title).Error; err != nil {
			return nil, err
		}
		if len(found) > 1 {
			plan.problem("there are %d podcasts with this title and no address, so it isn't clear which one this is", len(found))
			return nil, nil
		}
		if len(found) == 1 {
			plan.Podcast = &found[0]
		}
	}

	if plan.Podcast == nil && !plan.check {
		return nil, nil
	}
	if plan.Podcast != nil && (plan.Podcast.LastSyncAt != nil || !plan.Podcast.CheckFeed || !plan.check) {
		if plan.stopsChecking() {
			plan.note("its feed has never worked here, so it won't be checked anymore")
		} else if plan.Podcast.CheckFeed && !plan.check {
			plan.note("its feed will still be checked, since that's already set up. An admin can stop that in the podcast's options")
		}
		var known []models.Episode
		return known, i.DB.Omit("description").Find(&known, "podcast_id = ?", plan.Podcast.PodcastID).Error
	}
	title, known, err := i.Feeds.Contents(ctx, plan.rss)
	var feedErr *feeds.Error
	if errors.As(err, &feedErr) {
		plan.problem("its feed doesn't work (%v). If it's gone, set check_feed to false", feedErr)
		return nil, nil
	}
	if err == nil && title != "" && title != plan.Title {
		plan.note("its feed says that the title is %q, so that's what it will be called", title)
	}
	return known, err
}

// stopsChecking is for podcasts that someone added after their feed was already gone.
func (p *Plan) stopsChecking() bool {
	return p.Podcast != nil && p.Podcast.CheckFeed && p.Podcast.LastSyncAt == nil && !p.check
}
