// Package importer adds podcasts from archives, which docs/archives.md explains.
// Once that's done, nothing sets them apart from ones that we saved ourselves.
package importer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"podfish/api/archive"
	"podfish/api/covers"
	"podfish/api/database"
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

func readFile(root *os.Root, name string) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxArchiveSize+1))
	if err == nil && len(data) > maxArchiveSize {
		err = errors.New(name + " is too large")
	}
	return data, err
}

func (p *Plan) checkPodcast(root *os.Root) {
	podcast := p.archive.Podcast
	if p.Title = feeds.PlainText(podcast.Title); p.Title == "" {
		p.problem("the podcast has no title")
	}
	if podcast.RSS != nil {
		rss, err := feeds.NormalizeURL(*podcast.RSS)
		if err != nil {
			p.problem("rss isn't an address that starts with http:// or https://. If it's unknown, set it to null")
		}
		p.rss = rss
	}
	p.check = podcast.RSS != nil
	if podcast.CheckFeed != nil {
		if p.check = *podcast.CheckFeed; p.check && podcast.RSS == nil {
			p.problem("check_feed is true, but rss is null")
		}
	}
	p.checkImage(root, "the cover", podcast.Cover)
}

func (p *Plan) checkEpisodes(root *os.Root) {
	files, guids := map[string]int{}, map[string]int{}
	for index, entry := range p.archive.Episodes {
		name := fmt.Sprintf("episode %d (%q)", index+1, entry.Title)
		episode := Episode{Episode: entry}
		if episode.Title = feeds.PlainText(entry.Title); episode.Title == "" {
			p.problem("%s has no title", name)
		}
		if entry.Duration < 0 {
			p.problem("%s has a negative duration", name)
		}
		if entry.Published == nil {
			episode.publishedAt = time.Unix(int64(index)+1, 0).UTC() // Keeps their order.
		} else if date, err := archive.ParseDate(*entry.Published); err != nil {
			p.problem("%s: %v", name, err)
		} else if date.Year() <= 1970 || date.After(time.Now().AddDate(0, 0, 2)) {
			p.problem("%s can't be from %s. If the date is unknown, set it to null", name, *entry.Published)
		} else {
			episode.publishedAt = date
		}
		if other, ok := files[filepath.Clean(entry.File)]; ok {
			p.problem("%s has the same file as episode %d", name, other)
		}
		files[filepath.Clean(entry.File)] = index + 1
		if other, ok := guids[entry.GUID]; ok && entry.GUID != "" {
			p.problem("%s has the same guid as episode %d", name, other)
		}
		guids[entry.GUID] = index + 1
		if err := checkFile(root, entry.File, func(file *os.File) error {
			_, _, err := library.CheckAudio(file)
			return err
		}); err != nil {
			p.problem("%s: %s %v", name, quoted(entry.File), err)
		}
		p.checkImage(root, name, entry.Image)
		p.Episodes = append(p.Episodes, episode)
	}
}

func (p *Plan) checkImage(root *os.Root, name, path string) {
	if path == "" {
		return
	}
	err := checkFile(root, path, func(file *os.File) error { return covers.CheckImage(file) })
	if err != nil {
		p.problem("%s: %s can't be used as an image: %v", name, quoted(path), err)
	}
}

func quoted(path string) string {
	if path == "" {
		return "its file"
	}
	return fmt.Sprintf("%q", path)
}

// checkFile never follows a path out of the folder.
func checkFile(root *os.Root, path string, check func(*os.File) error) error {
	if path == "" {
		return errors.New("is missing")
	}
	info, err := root.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("doesn't exist")
	}
	if err != nil {
		return errors.New("can't be read, or isn't inside of the folder")
	}
	if !info.Mode().IsRegular() {
		return errors.New("isn't a file")
	}
	file, err := root.Open(path)
	if err != nil {
		return errors.New("can't be read")
	}
	defer file.Close()
	return check(file)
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

// match finds which episodes we already know. A wrong match is worse than none,
// because people would hear a different episode than they chose.
func (p *Plan) match(known []models.Episode) {
	byGUID := map[string]*models.Episode{}
	for i := range known {
		byGUID[known[i].GUID] = &known[i]
	}
	taken := map[string]int{}
	for i := range p.Episodes {
		if match := byGUID[p.Episodes[i].GUID]; match != nil && p.Episodes[i].GUID != "" {
			p.Episodes[i].Match = match
			taken[match.GUID] = i + 1
			if len(feeds.FindSimilar([]models.Episode{*match}, p.Episodes[i].Title, p.Episodes[i].publishedAt)) == 0 {
				p.note("episode %d (%q) has the guid of %q from %s. Is that the same one?",
					i+1, p.Episodes[i].Title, match.Title, match.PublishedAt.Format(time.DateOnly))
			}
		}
	}
	for i := range p.Episodes {
		episode := &p.Episodes[i]
		if episode.Match != nil {
			continue
		}
		name := fmt.Sprintf("episode %d (%q)", i+1, episode.Title)
		similar := feeds.FindSimilar(known, episode.Title, episode.publishedAt)
		if episode.GUID != "" { // Different IDs can still be the same episode, but only if there's nothing better for it.
			if len(similar) == 1 && taken[similar[0].GUID] == 0 {
				episode.Match = byGUID[similar[0].GUID]
				taken[similar[0].GUID] = i + 1
			}
			continue
		}
		switch {
		case len(similar) > 1:
			p.problem("%s could be any of %d episodes with the same title and date. Add its guid", name, len(similar))
		case len(similar) == 1 && taken[similar[0].GUID] > 0:
			p.problem("%s is the same episode as number %d. Remove one of them, or add their guids", name, taken[similar[0].GUID])
		case len(similar) == 1:
			episode.Match = byGUID[similar[0].GUID]
			taken[similar[0].GUID] = i + 1
		default:
			p.compareNew(i, name)
		}
	}
	for i, episode := range p.Episodes {
		if episode.Match == nil && episode.GUID == "" && episode.Published != nil {
			for _, other := range known {
				if taken[other.GUID] != 0 && other.PublishedAt.Format(time.DateOnly) == episode.publishedAt.Format(time.DateOnly) {
					p.note("episode %d (%q) is new, but it's from the same day as %q. Is that the same one?", i+1, episode.Title, other.Title)
					break
				}
			}
		}
	}
}

// compareNew looks for an earlier entry that seems to be the same new episode.
func (p *Plan) compareNew(index int, name string) {
	for other := range index {
		earlier := p.Episodes[other]
		if earlier.Match != nil || earlier.GUID != "" {
			continue
		}
		candidate := []models.Episode{{Title: earlier.Title, PublishedAt: earlier.publishedAt}}
		if len(feeds.FindSimilar(candidate, p.Episodes[index].Title, p.Episodes[index].publishedAt)) > 0 {
			p.problem("%s has the same title and date as number %d. Remove one of them, or add their guids", name, other+1)
			return
		}
	}
}

// skip finds episodes that we already have files for.
func (i *Importer) skip(root *os.Root, plan *Plan) error {
	saved := map[string]bool{}
	if plan.Podcast != nil {
		var episodeIDs []string
		err := i.DB.Table("saved_episodes").
			Joins("JOIN episodes ON episodes.episode_id = saved_episodes.episode_id").
			Where("episodes.podcast_id = ? AND saved_episodes.path <> ''", plan.Podcast.PodcastID).
			Pluck("saved_episodes.episode_id", &episodeIDs).Error
		if err != nil {
			return err
		}
		for _, episodeID := range episodeIDs {
			saved[episodeID] = true
		}
	}
	type sizedFile struct {
		size int64
		hash string
	}
	sizes, seen := map[int64]int{}, map[sizedFile]string{}
	for _, episode := range plan.Episodes {
		if info, err := root.Stat(episode.File); err == nil {
			sizes[info.Size()]++
		}
	}
	for index := range plan.Episodes {
		episode := &plan.Episodes[index]
		if episode.Match != nil && saved[episode.Match.EpisodeID] {
			episode.Skip = "already saved"
			continue
		}
		file, err := root.Open(episode.File)
		if err != nil {
			return err
		}
		err = func() error {
			defer file.Close()
			info, err := file.Stat()
			if err != nil {
				return err
			}
			if plan.Podcast != nil && episode.Match == nil {
				same, err := i.Library.FindSame(plan.Podcast.PodcastID, file)
				if err != nil {
					return err
				}
				if same != "" {
					episode.Skip = fmt.Sprintf("the same audio as %q, which is already saved", same)
					return nil
				}
			}
			if sizes[info.Size()] > 1 {
				key := sizedFile{size: info.Size()}
				if key.hash, err = hashOf(file); err != nil {
					return err
				}
				if same := seen[key]; same != "" && episode.Match == nil {
					episode.Skip = fmt.Sprintf("the same audio as %q", same)
					return nil
				}
				seen[key] = episode.Title
			}
			plan.size += info.Size()
			return nil
		}()
		if err != nil {
			return err
		}
	}
	return nil
}

func hashOf(file io.ReadSeeker) (string, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err := io.Copy(hash, file)
	return string(hash.Sum(nil)), err
}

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
