package library

import (
	"io"
	"log"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"podfish/api/database"
	"podfish/api/models"
)

const (
	retryCover = 24 * time.Hour
	retryImage = 7 * 24 * time.Hour
)

func needsCover(podcast models.Podcast) bool {
	return canDownload(podcast.ImageURL) && podcast.ImageURL != podcast.CoverFrom && isDue(podcast.CoverTriedAt, retryCover)
}

func needsImage(episode savedDetails) bool {
	return canDownload(episode.ImageURL) && episode.ImagePath == "" && isDue(episode.ImageTriedAt, retryImage)
}

func needsImages(podcast models.Podcast, saved []savedDetails) bool {
	return needsCover(podcast) || slices.ContainsFunc(saved, needsImage)
}

func canDownload(url string) bool { return strings.HasPrefix(url, "http") }

func isDue(tried *time.Time, wait time.Duration) bool {
	return tried == nil || time.Since(*tried) > wait
}

// saveImages keeps the original images. Apps and browsers only ever get our own
// copies, since these came from strangers.
func (l *Library) saveImages(root *os.Root, folder string, podcast *models.Podcast, saved []savedDetails) error {
	if needsCover(*podcast) {
		if err := l.saveCover(root, folder, podcast); err != nil {
			return err
		}
	}
	images := map[string]string{podcast.ImageURL: podcast.CoverPath}
	for _, episode := range saved {
		if episode.ImagePath != "" {
			images[episode.ImageURL] = episode.ImagePath
		}
	}
	for i := range saved {
		episode := &saved[i]
		if !needsImage(*episode) {
			continue
		}
		name, known := images[episode.ImageURL]
		if !known {
			var err error
			if name, err = l.saveImage(root, podcast, episode); err != nil {
				return err
			}
			images[episode.ImageURL] = name
		}
		episode.ImagePath = name
		err := l.db.Model(&models.SavedEpisode{}).Where("episode_id = ? AND path <> ''", episode.EpisodeID).
			Updates(map[string]any{"image_path": name, "image_tried_at": database.Now()}).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) saveCover(root *os.Root, folder string, podcast *models.Podcast) error {
	original, err := l.covers.Original(podcast.ImageURL)
	if err != nil {
		log.Printf("Unable to save the cover of podcast %v: %v", podcast.PodcastID, err)
		return l.db.Model(podcast).Update("cover_tried_at", database.Now()).Error
	}
	defer original.Discard()
	return l.replaceCover(root, folder, podcast, original, original.Extension)
}

func (l *Library) replaceCover(root *os.Root, folder string, podcast *models.Podcast, file io.ReadSeeker, extension string) error {
	old := podcast.CoverPath
	name, err := l.keepFile(root, file, path.Join(folder, "cover"), extension, old)
	if err != nil {
		return err
	}
	err = l.db.Model(podcast).Updates(map[string]any{
		"cover_from": podcast.ImageURL, "cover_path": name, "cover_tried_at": database.Now(),
	}).Error
	if err != nil {
		return err
	}
	if old == "" || old == name {
		return nil
	}
	l.removeFiles(old)
	// Those that were the same as the old one.
	return l.db.Model(&models.SavedEpisode{}).Where("image_path = ?", old).Update("image_path", name).Error
}

// saveImage returns an empty name if the image isn't available.
func (l *Library) saveImage(root *os.Root, podcast *models.Podcast, episode *savedDetails) (string, error) {
	original, err := l.covers.Original(episode.ImageURL)
	if err != nil {
		log.Printf("Unable to save the image of episode %v: %v", episode.EpisodeID, err)
		return "", nil
	}
	defer original.Discard()
	// Many podcasts give every episode its own copy of the cover.
	if podcast.CoverPath != "" {
		if same, err := isSame(root, podcast.CoverPath, original); err == nil && same {
			return podcast.CoverPath, nil
		}
	}
	base := strings.TrimSuffix(episode.Path, path.Ext(episode.Path))
	return l.keepFile(root, original, base, original.Extension, "")
}

// removeUnusedImage deletes an image unless the podcast or another episode has it too.
func (l *Library) removeUnusedImage(name string) error {
	if name == "" {
		return nil
	}
	var count int64
	err := l.db.Raw(`SELECT (SELECT COUNT(*) FROM saved_episodes WHERE image_path = ?) +
		(SELECT COUNT(*) FROM podcasts WHERE cover_path = ?)`, name, name).Scan(&count).Error
	if err == nil && count == 0 {
		l.removeFiles(name)
	}
	return err
}
