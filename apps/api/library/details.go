package library

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"podfish/api/archive"
	"podfish/api/database"
	"podfish/api/models"
)

const (
	detailsDelay    = 5 * time.Second // Often, several episodes are saved in a row.
	detailsInterval = time.Hour       // Feeds change too.

	retryCover = 24 * time.Hour
	retryImage = 7 * 24 * time.Hour
)

// details are the descriptions and original images that go next to the audio, so
// that other apps can use them. We never read them back.
type details struct {
	mu      sync.Mutex
	changed map[string]bool // podcasts to update soon
	wake    chan struct{}
	written map[string][sha256.Size]byte // saves waking up the drive if nothing is new
}

func newDetails() details {
	return details{changed: map[string]bool{}, wake: make(chan struct{}, 1), written: map[string][sha256.Size]byte{}}
}

// changed has a podcast's details updated soon.
func (l *Library) changed(podcastID string) {
	l.details.mu.Lock()
	l.details.changed[podcastID] = true
	l.details.mu.Unlock()
	select {
	case l.details.wake <- struct{}{}:
	default:
	}
}

func (l *Library) keepDetails(ctx context.Context) {
	ticker := time.NewTicker(detailsInterval)
	defer ticker.Stop()
	l.updateAllDetails(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.details.wake:
			select {
			case <-ctx.Done():
				return
			case <-time.After(detailsDelay):
			}
			l.updateChangedDetails(ctx)
		case <-ticker.C:
			l.updateAllDetails(ctx)
		}
	}
}

func (l *Library) updateAllDetails(ctx context.Context) {
	var podcastIDs []string
	err := l.db.Raw(`SELECT podcast_id FROM podcasts WHERE cover_path <> ''
		UNION SELECT episodes.podcast_id FROM episodes
		JOIN saved_episodes ON saved_episodes.episode_id = episodes.episode_id AND saved_episodes.path <> ''`).
		Scan(&podcastIDs).Error
	if err != nil {
		log.Printf("Error finding podcasts with saved episodes: %v", err)
		return
	}
	l.updateDetails(ctx, podcastIDs)
}

func (l *Library) updateChangedDetails(ctx context.Context) {
	l.details.mu.Lock()
	var podcastIDs []string
	for podcastID := range l.details.changed {
		podcastIDs = append(podcastIDs, podcastID)
	}
	clear(l.details.changed)
	l.details.mu.Unlock()
	l.updateDetails(ctx, podcastIDs)
}

func (l *Library) updateDetails(ctx context.Context, podcastIDs []string) {
	for _, podcastID := range podcastIDs {
		if ctx.Err() != nil {
			return
		}
		if err := l.UpdateDetails(podcastID); err != nil {
			log.Printf("Error updating the details of saved podcast %v: %v", podcastID, err)
		}
	}
}

type savedDetails struct {
	models.SavedEpisode
	Description string
	Duration    int
	GUID        string `gorm:"column:guid"`
	ImageURL    string
	PublishedAt time.Time
	Title       string
}

// UpdateDetails writes what we know about a podcast to its folder, or removes
// that if none of its episodes are saved anymore.
func (l *Library) UpdateDetails(podcastID string) error {
	var saved []savedDetails
	err := l.db.Table("saved_episodes").
		Select("saved_episodes.*, episodes.description, episodes.duration, episodes.guid, episodes.image_url, episodes.published_at, episodes.title").
		Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id").
		Where("episodes.podcast_id = ? AND saved_episodes.path <> ''", podcastID).
		Order("episodes.published_at, episodes.episode_id").
		Find(&saved).Error
	if err != nil {
		return err
	}
	folder, err := l.folder(podcastID)
	if err != nil {
		return err
	}
	// Files from before podcasts had their own folders can be somewhere else.
	saved = slices.DeleteFunc(saved, func(episode savedDetails) bool { return path.Dir(episode.Path) != folder })
	var podcast models.Podcast
	if err := l.db.First(&podcast, "podcast_id = ?", podcastID).Error; err != nil {
		return err
	}
	data, err := archive.Encode(describe(folder, podcast, saved))
	if err != nil {
		return err
	}
	if len(saved) > 0 && l.isWritten(podcastID, data) && !needsImages(podcast, saved) {
		return nil // Checking the drive would wake it up.
	}
	problem := l.Check()
	if problem != nil && problem != errFull {
		return nil // Admins are told about it already.
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return err
	}
	defer root.Close()

	if len(saved) == 0 {
		l.removeFiles(podcast.CoverPath, path.Join(folder, archive.FileName))
		l.forget(podcastID)
		return l.db.Model(&podcast).Updates(map[string]any{"cover_from": "", "cover_path": "", "cover_tried_at": nil}).Error
	}
	if problem == nil {
		if err := l.saveImages(root, folder, &podcast, saved); err != nil {
			return err
		}
		if data, err = archive.Encode(describe(folder, podcast, saved)); err != nil {
			return err
		}
	}
	return l.writeDetails(root, podcastID, path.Join(folder, archive.FileName), data)
}

func describe(folder string, podcast models.Podcast, saved []savedDetails) archive.Archive {
	inside := func(name string) string {
		if name == "" || path.Dir(name) != folder {
			return ""
		}
		return path.Base(name)
	}
	described := archive.Archive{
		Version: archive.Version,
		Podcast: archive.Podcast{
			Title:       podcast.Title,
			CheckFeed:   &podcast.CheckFeed,
			Author:      podcast.Author,
			Description: podcast.Description,
			Cover:       inside(podcast.CoverPath),
		},
		Episodes: []archive.Episode{},
	}
	if podcast.RSS != "" {
		described.Podcast.RSS = &podcast.RSS
	}
	for _, episode := range saved {
		entry := archive.Episode{
			File:        inside(episode.Path),
			Title:       episode.Title,
			Duration:    episode.Duration,
			Description: episode.Description,
		}
		if isKnown(episode.PublishedAt) {
			published := episode.PublishedAt.UTC().Format(time.RFC3339)
			entry.Published = &published
		}
		if !strings.HasPrefix(episode.GUID, models.UnknownGUID) {
			entry.GUID = episode.GUID
		}
		if episode.ImagePath != podcast.CoverPath {
			entry.Image = inside(episode.ImagePath)
		}
		described.Episodes = append(described.Episodes, entry)
	}
	return described
}

func (l *Library) isWritten(podcastID string, data []byte) bool {
	l.details.mu.Lock()
	defer l.details.mu.Unlock()
	return l.details.written[podcastID] == sha256.Sum256(data)
}

func (l *Library) writeDetails(root *os.Root, podcastID, name string, data []byte) error {
	partial := marker + "-" + podcastID + "-details" + partialSuffix
	defer root.Remove(partial)
	if err := root.WriteFile(partial, data, 0o644); err != nil {
		return err
	}
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	if err := root.Rename(partial, name); err != nil {
		return err
	}
	l.details.mu.Lock()
	l.details.written[podcastID] = sha256.Sum256(data)
	l.details.mu.Unlock()
	return nil
}

func (l *Library) forget(podcastID string) {
	l.details.mu.Lock()
	delete(l.details.written, podcastID)
	l.details.mu.Unlock()
}

func needsCover(podcast models.Podcast) bool {
	return canDownload(podcast.ImageURL) && podcast.ImageURL != podcast.CoverFrom && isDue(podcast.CoverTriedAt, retryCover)
}

func needsImage(episode savedDetails) bool {
	return canDownload(episode.ImageURL) && episode.ImagePath == "" && isDue(episode.ImageTriedAt, retryImage)
}

func needsImages(podcast models.Podcast, saved []savedDetails) bool {
	return needsCover(podcast) || slices.ContainsFunc(saved, needsImage)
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

func canDownload(url string) bool { return strings.HasPrefix(url, "http") }

func isDue(tried *time.Time, wait time.Duration) bool {
	return tried == nil || time.Since(*tried) > wait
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

// keepFile copies a file into the podcasts folder. It only gets its final name
// once it's complete.
func (l *Library) keepFile(root *os.Root, source io.ReadSeeker, base, extension, current string) (string, error) {
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	name, err := reserveName(root, base, extension, current)
	if err != nil {
		return "", err
	}
	partial := marker + "-" + fmt.Sprintf("%x", sha256.Sum256([]byte(name))) + partialSuffix
	file, err := root.Create(partial)
	if err == nil {
		defer root.Remove(partial) // Does nothing once it's been renamed.
		_, err = io.Copy(file, source)
		err = errors.Join(err, file.Sync(), file.Close())
	}
	if err == nil {
		err = root.Rename(partial, name)
	}
	if err != nil && name != current {
		root.Remove(name)
	}
	return name, err
}

// isSame compares a file in the podcasts folder with another one.
func isSame(root *os.Root, name string, other io.ReadSeeker) (bool, error) {
	file, err := root.Open(name)
	if err != nil {
		return false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return false, err
	}
	size, err := other.Seek(0, io.SeekEnd)
	if err != nil || size != info.Size() {
		return false, err
	}
	if _, err := other.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	first, second := sha256.New(), sha256.New()
	if _, err := io.Copy(first, file); err != nil {
		return false, err
	}
	if _, err := io.Copy(second, other); err != nil {
		return false, err
	}
	return string(first.Sum(nil)) == string(second.Sum(nil)), nil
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
