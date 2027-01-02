package covers

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"

	"gorm.io/gorm/clause"
)

// importedPrefix stands in for the address of covers that came from a file.
const importedPrefix = "imported:"

var extensions = map[string]string{"gif": ".gif", "jpeg": ".jpg", "png": ".png", "webp": ".webp"}

// Original is an image that we've been able to open, exactly as it was sent.
type Original struct {
	*os.File
	Extension string // by its contents
}

// Discard deletes the temporary file.
func (o *Original) Discard() { discard(o.File) }

// Original downloads an image to keep, along with both sizes of our copy, since
// it may not be there later.
func (s *Store) Original(url string) (*Original, error) {
	s.slots <- struct{}{}
	defer func() { <-s.slots }()
	file, cover, err := s.download(url, nil)
	if err != nil {
		return nil, err
	}
	extension, err := s.copy(url, file)
	if err == nil {
		err = s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(cover).Error
	}
	if err != nil {
		discard(file)
		return nil, err
	}
	return &Original{file, extension}, nil
}

// Import makes our copies of an image from a file. If it isn't known where the
// image came from, it gets an address that stands for it.
func (s *Store) Import(url string, file io.ReadSeeker) (_, extension string, err error) {
	if url == "" {
		hash := sha256.New()
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return "", "", err
		}
		if _, err := io.Copy(hash, file); err != nil {
			return "", "", err
		}
		url = fmt.Sprintf("%s%x", importedPrefix, hash.Sum(nil))
	}
	extension, err = s.copy(url, file)
	return url, extension, err
}

// CheckImage is quicker than opening all of it, but can't tell if it's cut off.
func CheckImage(file io.ReadSeeker) error {
	_, err := openImage(file)
	return err
}

// copy makes the sizes that we don't have yet, and returns the type of the image.
func (s *Store) copy(url string, file io.ReadSeeker) (string, error) {
	format, err := openImage(file)
	if err != nil {
		return "", err
	}
	for _, size := range []Size{Small, Large} {
		path := s.path(url, size)
		if done, err := check(path); done && err == nil {
			continue
		}
		data, err := s.shrink(file, size)
		if err != nil {
			return "", err
		}
		if err := s.write(path, data); err != nil {
			return "", err
		}
	}
	return extensions[format], nil
}

func openImage(file io.ReadSeeker) (format string, err error) {
	defer func() { // Like in shrink.
		if recover() != nil {
			err = errors.New("image is broken")
		}
	}()
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return "", err
	}
	if size > maxFileSize {
		return "", errors.New("image file is too large")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	config, format, err := image.DecodeConfig(file)
	if err != nil {
		return "", err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxPixels/config.Height {
		return "", errors.New("image dimensions are too large")
	}
	return format, nil
}

// saved has the names of our copies for everything that's saved on the server, and
// of covers that we can't download again.
func (s *Store) saved() (map[string]bool, error) {
	var urls []string
	err := s.db.Raw(`
		SELECT episodes.image_url FROM episodes
		JOIN saved_episodes ON saved_episodes.episode_id = episodes.episode_id AND saved_episodes.path <> ''
		UNION
		SELECT podcasts.image_url FROM podcasts WHERE podcasts.image_url LIKE ? OR EXISTS (SELECT 1 FROM episodes
			JOIN saved_episodes ON saved_episodes.episode_id = episodes.episode_id AND saved_episodes.path <> ''
			WHERE episodes.podcast_id = podcasts.podcast_id)`, importedPrefix+"%").Scan(&urls).Error
	names := map[string]bool{}
	for _, url := range urls {
		for _, size := range []Size{Small, Large} {
			names[filepath.Base(s.path(url, size))] = true
		}
	}
	return names, err
}
