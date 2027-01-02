package importer

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/feeds"
	"podfish/api/models"
)

// Import does what was planned. If it's interrupted, making a new plan picks up
// where it stopped.
func (i *Importer) Import(ctx context.Context, plan *Plan, report func(done int, title string)) error {
	if len(plan.Problems) > 0 {
		return errors.New("the archive has problems")
	}
	root, err := os.OpenRoot(plan.Folder)
	if err != nil {
		return err
	}
	defer root.Close()
	podcast, err := i.addPodcast(ctx, plan)
	if err != nil {
		return err
	}
	plan.Podcast = podcast
	if err := i.fillGaps(root, podcast, plan); err != nil {
		return err
	}
	done := 0
	for _, episode := range plan.Episodes {
		if episode.Skip != "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := i.importEpisode(root, podcast, episode); err != nil {
			return fmt.Errorf("%q: %w", episode.Title, err)
		}
		done++
		report(done, episode.Title)
	}
	return i.Library.UpdateDetails(podcast.PodcastID)
}

func (i *Importer) addPodcast(ctx context.Context, plan *Plan) (*models.Podcast, error) {
	if plan.stopsChecking() {
		if err := i.Feeds.SetCheck(plan.Podcast.PodcastID, false).Error; err != nil {
			return nil, err
		}
		plan.Podcast.CheckFeed = false
	}
	if plan.Podcast != nil && !plan.Podcast.CheckFeed {
		return plan.Podcast, nil
	}
	if plan.Podcast != nil || plan.check {
		return i.Feeds.Add(ctx, plan.rss)
	}
	podcast := &models.Podcast{
		PodcastID:  uuid.NewString(),
		RSS:        plan.rss,
		Title:      plan.Title,
		NextSyncAt: database.Now(),
		SaveMode:   models.SaveOff,
	}
	return podcast, i.DB.Create(podcast).Error
}

// fillGaps never replaces what came from the feed.
func (i *Importer) fillGaps(root *os.Root, podcast *models.Podcast, plan *Plan) error {
	given := plan.archive.Podcast
	updates := map[string]any{}
	if podcast.Title == "" {
		updates["title"] = plan.Title
	}
	if podcast.Author == "" && given.Author != "" {
		updates["author"] = feeds.PlainText(given.Author)
	}
	if podcast.Description == "" && given.Description != "" {
		updates["description"] = feeds.CleanDescription(given.Description)
	}
	if len(updates) > 0 {
		if err := i.DB.Model(podcast).Updates(updates).Error; err != nil {
			return err
		}
	}
	if given.Cover == "" || podcast.CoverPath != "" || (podcast.ImageURL != "" && podcast.CheckFeed) {
		return nil
	}
	file, err := root.Open(given.Cover)
	if err != nil {
		return err
	}
	defer file.Close()
	url, extension, err := i.Covers.Import(podcast.ImageURL, file)
	if err != nil {
		return fmt.Errorf("the cover: %w", err)
	}
	if err := i.DB.Model(podcast).Update("image_url", url).Error; err != nil {
		return err
	}
	podcast.ImageURL = url
	return i.Library.AdoptCover(podcast, file, extension)
}

func (i *Importer) importEpisode(root *os.Root, podcast *models.Podcast, entry Episode) error {
	episode, err := i.findOrDescribe(podcast, entry)
	if err != nil {
		return err
	}
	var image *os.File
	extension := ""
	if entry.Image != "" {
		if image, err = root.Open(entry.Image); err != nil {
			return err
		}
		defer image.Close()
		if extension, err = i.importImage(podcast, episode, image); err != nil {
			return fmt.Errorf("its image: %w", err)
		}
	}
	file, err := root.Open(entry.File)
	if err != nil {
		return err
	}
	defer file.Close()
	added, err := i.Library.Adopt(episode, file)
	if err != nil || !added || image == nil {
		return err
	}
	return i.Library.AdoptImage(episode.EpisodeID, image, extension)
}

func (i *Importer) findOrDescribe(podcast *models.Podcast, entry Episode) (*models.Episode, error) {
	guid := entry.GUID
	if entry.Match != nil {
		guid = entry.Match.GUID
	}
	if guid != "" {
		var found models.Episode
		err := i.DB.First(&found, "podcast_id = ? AND guid = ?", podcast.PodcastID, guid).Error
		if err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			return &found, err
		}
	}
	episodeID := uuid.NewString()
	if guid == "" {
		guid = models.UnknownGUID + episodeID
	}
	return &models.Episode{
		EpisodeID:   episodeID,
		PodcastID:   podcast.PodcastID,
		GUID:        guid,
		Title:       entry.Title,
		Description: feeds.CleanDescription(entry.Description),
		PublishedAt: entry.publishedAt,
		Duration:    entry.Duration,
		CreatedAt:   database.Now(),
	}, nil
}

// importImage makes our copies. A new episode gets its address from the image,
// unless it's the same as the podcast's.
func (i *Importer) importImage(podcast *models.Podcast, episode *models.Episode, image *os.File) (string, error) {
	url, extension, err := i.Covers.Import(episode.ImageURL, image)
	if err != nil || url == episode.ImageURL || url == podcast.ImageURL {
		return extension, err
	}
	episode.ImageURL = url
	// It may exist already, just without an image.
	return extension, i.DB.Model(&models.Episode{}).Where("episode_id = ?", episode.EpisodeID).Update("image_url", url).Error
}
