package library

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

// CheckAudio returns the type of an audio file and its extension.
func CheckAudio(file *os.File) (contentType, extension string, err error) {
	info, err := file.Stat()
	if err != nil {
		return "", "", err
	}
	if info.Size() > maxFileSize {
		return "", "", errors.New("is larger than 2 GB")
	}
	start := make([]byte, 512)
	count, err := file.ReadAt(start, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	claimed := ""
	if strings.EqualFold(path.Ext(file.Name()), ".mp3") {
		claimed = "audio/mpeg"
	}
	contentType, extension = detectAudio(start[:count], claimed)
	if contentType == "" {
		return "", "", errors.New("isn't audio")
	}
	return contentType, extension, nil
}

// CheckSpace returns what's stopping files of a total size from being saved, if anything.
func (l *Library) CheckSpace(size int64) error {
	if problem := l.Check(); problem != nil {
		return problem
	}
	free, err := l.Free()
	if err != nil {
		return err
	}
	if free < l.minFree || uint64(size) > free-l.minFree {
		return fmt.Errorf("there isn't enough space for another %.1f GB", float64(size)/1e9)
	}
	return nil
}

// Adopt copies a file into the podcasts folder as an episode's audio, and creates
// the episode if it's new. It returns false if the episode has a file already.
func (l *Library) Adopt(episode *models.Episode, file *os.File) (bool, error) {
	contentType, extension, err := CheckAudio(file)
	if err != nil {
		return false, err
	}
	info, err := file.Stat()
	if err != nil {
		return false, err
	}
	folder, err := l.folder(episode.PodcastID)
	if err != nil {
		return false, err
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return false, err
	}
	defer root.Close()
	name, err := l.keepFile(root, file, audioName(folder, episode.EpisodeID, episode.Title, episode.PublishedAt), extension, "")
	if err != nil {
		return false, err
	}

	now, added := database.Now(), false
	err = l.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(episode).Error; err != nil {
			return err
		}
		// The server may have been waiting to download it, or done so in the meantime.
		result := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "episode_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"is_manual", "next_attempt_at", "attempts", "error", "path", "content_type", "size", "saved_at"}),
			Where:     clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "saved_episodes.path = ''"}}},
		}).Create(&models.SavedEpisode{
			EpisodeID: episode.EpisodeID, IsManual: true, Path: name, ContentType: contentType, Size: info.Size(), SavedAt: &now,
		})
		added = result.RowsAffected > 0
		return result.Error
	})
	if err != nil || !added {
		root.Remove(name)
	}
	return added, err
}

// AdoptImage keeps the original of an episode's image, next to its audio.
func (l *Library) AdoptImage(episodeID string, file io.ReadSeeker, extension string) error {
	var saved struct {
		Path      string
		CoverPath string
	}
	err := savedEpisodes(l.db).Select("saved_episodes.path, podcasts.cover_path").
		Joins("JOIN podcasts ON podcasts.podcast_id = episodes.podcast_id").
		Where("saved_episodes.episode_id = ? AND saved_episodes.path <> ''", episodeID).
		Take(&saved).Error
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	name := saved.CoverPath
	same := false
	if name != "" {
		same, _ = isSame(root, name, file)
	}
	if !same {
		if name, err = l.keepFile(root, file, strings.TrimSuffix(saved.Path, path.Ext(saved.Path)), extension, ""); err != nil {
			return err
		}
	}
	return l.db.Model(&models.SavedEpisode{}).Where("episode_id = ?", episodeID).
		Updates(map[string]any{"image_path": name, "image_tried_at": database.Now()}).Error
}

// AdoptCover keeps the original of a podcast's cover.
func (l *Library) AdoptCover(podcast *models.Podcast, file io.ReadSeeker, extension string) error {
	folder, err := l.folder(podcast.PodcastID)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return l.replaceCover(root, folder, podcast, file, extension)
}

// SavedIDs has the episodes of a podcast that we have files for.
func (l *Library) SavedIDs(podcastID string) (map[string]bool, error) {
	var episodeIDs []string
	err := savedEpisodes(l.db).
		Where("episodes.podcast_id = ? AND saved_episodes.path <> ''", podcastID).
		Pluck("saved_episodes.episode_id", &episodeIDs).Error
	saved := map[string]bool{}
	for _, episodeID := range episodeIDs {
		saved[episodeID] = true
	}
	return saved, err
}

// FindSame returns the title of an episode of a podcast that already has the same audio.
func (l *Library) FindSame(podcastID string, file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	var saved []struct{ Path, Title string }
	err = savedEpisodes(l.db).Select("saved_episodes.path, episodes.title").
		Where("episodes.podcast_id = ? AND saved_episodes.path <> '' AND saved_episodes.size = ?", podcastID, info.Size()).
		Find(&saved).Error
	if err != nil || len(saved) == 0 {
		return "", err
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for _, episode := range saved {
		same, err := isSame(root, episode.Path, file)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if same {
			return episode.Title, nil
		}
	}
	return "", nil
}
