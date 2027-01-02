package library

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"strings"

	"podfish/api/models"
)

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

// reserveName finds a name that isn't in use, and creates an empty file there so
// that nothing else takes it. The current file, if any, can be replaced.
func reserveName(root *os.Root, base, extension, current string) (string, error) {
	if err := root.MkdirAll(path.Dir(base), 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		name := base + extension
		if i > 1 {
			name = fmt.Sprintf("%s (%d)%s", base, i, extension)
		}
		if name == current {
			return name, nil // Replaces the old copy.
		}
		file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return name, file.Close()
	}
}

// Open returns an episode's file, or an error that matches os.ErrNotExist.
func (l *Library) Open(saved models.SavedEpisode) (*os.File, error) {
	if saved.Path == "" {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Open(saved.Path)
}

func (l *Library) removeFiles(paths ...string) {
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		log.Printf("Error opening the podcasts folder: %v", err)
		return
	}
	defer root.Close()
	for _, name := range paths {
		if name == "" {
			continue
		}
		if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("Error deleting a saved episode: %v", err)
		}
		root.Remove(path.Dir(name)) // This only works once it's empty.
	}
}

// deletePartials cleans up after a crash.
func (l *Library) deletePartials() {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), marker) && strings.HasSuffix(entry.Name(), partialSuffix) {
			l.removeFiles(entry.Name())
		}
	}
}
