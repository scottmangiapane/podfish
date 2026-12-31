package library

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// reserveName picks a readable name that isn't in use, and creates an empty file
// there so that nothing else takes it.
func reserveName(root *os.Root, job *job, extension string) (string, error) {
	folder := cleanName(job.PodcastTitle)
	if err := root.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	base := path.Join(folder, cleanName(job.Title))
	if job.PublishedAt.Year() > 1970 { // Otherwise, it's unknown.
		base = path.Join(folder, job.PublishedAt.Format(time.DateOnly)+" "+cleanName(job.Title))
	}
	for i := 1; ; i++ {
		name := base + extension
		if i > 1 {
			name = fmt.Sprintf("%s (%d)%s", base, i, extension)
		}
		if name == job.Path {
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

// cleanName makes a title from a feed safe to use as a file name, including on
// network drives that are shared with Windows.
func cleanName(title string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`/\:|`, r):
			return '-'
		case strings.ContainsRune(`*?"<>`, r):
			return -1
		case r == utf8.RuneError, unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, title)
	name = strings.Join(strings.Fields(name), " ")
	for len(name) > maxNameBytes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	// Names that start with a dot are hidden or refer to other folders.
	if name = strings.Trim(name, ". "); name == "" {
		return "Untitled"
	}
	return name
}
