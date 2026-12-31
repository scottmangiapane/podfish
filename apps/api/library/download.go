package library

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"podfish/api/models"
)

const (
	maxFileSize  = 2 << 30
	maxNameBytes = 150 // Most file systems allow 255, and there's a date and an extension too.
	stallTimeout = time.Minute
)

// These are shown to admins. They leave out addresses, which can be private.
var (
	errNotAudio    = errors.New("The podcast's server sent something that isn't audio.")
	errTooLarge    = errors.New("The file is larger than 2 GB.")
	errInterrupted = errors.New("The download was interrupted.")
	errUnreachable = errors.New("Couldn't reach the podcast's server.")
)

// download saves an episode's audio. It only gets its final name once it's complete.
func (l *Library) download(ctx context.Context, job *job) (*models.SavedEpisode, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.AudioURL, nil)
	if err != nil {
		return nil, errUnreachable
	}
	res, err := l.client.Do(req)
	if err != nil {
		return nil, errUnreachable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("The podcast's server responded with HTTP %d.", res.StatusCode)
	}

	free, err := l.Free()
	if err != nil {
		return nil, errUnwritable
	}
	if res.ContentLength > maxFileSize {
		return nil, errTooLarge
	}
	if free < l.minFree || (res.ContentLength > 0 && uint64(res.ContentLength) > free-l.minFree) {
		return nil, errFull
	}
	limit := min(uint64(maxFileSize), free-l.minFree)

	stalled := time.AfterFunc(stallTimeout, cancel)
	defer stalled.Stop()
	body := &watchedReader{reader: res.Body, onRead: func() { stalled.Reset(stallTimeout) }}
	start := make([]byte, 512)
	count, err := io.ReadFull(body, start)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, errInterrupted
	}
	start = start[:count]
	contentType, extension := detectAudio(start, res.Header.Get("Content-Type"))
	if contentType == "" {
		return nil, errNotAudio
	}

	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return nil, errUnwritable
	}
	defer root.Close()
	partial := marker + "-" + job.EpisodeID + partialSuffix
	file, err := root.Create(partial)
	if err != nil {
		return nil, errUnwritable
	}
	defer root.Remove(partial) // Does nothing once it's been renamed.
	size, err := io.Copy(file, io.LimitReader(io.MultiReader(bytes.NewReader(start), body), int64(limit)+1))
	switch {
	case body.err != nil:
		err = errInterrupted
	case err != nil:
		err = errUnwritable
	case size > maxFileSize:
		err = errTooLarge
	case uint64(size) > limit:
		err = errFull
	default:
		if file.Sync() != nil {
			err = errUnwritable
		}
	}
	if closeErr := file.Close(); err == nil && closeErr != nil {
		err = errUnwritable
	}
	if err != nil {
		return nil, err
	}

	name, err := reserveName(root, job, extension)
	if err != nil {
		return nil, errUnwritable
	}
	if err := root.Rename(partial, name); err != nil {
		if name != job.Path {
			root.Remove(name)
		}
		return nil, errUnwritable
	}
	return &models.SavedEpisode{ContentType: contentType, Path: name, Size: size}, nil
}

type watchedReader struct {
	err    error // other than reaching the end
	onRead func()
	reader io.Reader
}

func (r *watchedReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.onRead()
	if err != nil && err != io.EOF {
		r.err = err
	}
	return n, err
}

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

// detectAudio goes by the contents, since servers often get the type wrong. It
// returns nothing for error pages and anything else that isn't audio.
func detectAudio(start []byte, claimed string) (contentType, extension string) {
	has := func(offset int, text string) bool {
		return len(start) >= offset+len(text) && string(start[offset:offset+len(text)]) == text
	}
	switch {
	case has(0, "ID3"):
		return "audio/mpeg", ".mp3"
	case has(4, "ftyp"):
		return "audio/mp4", ".m4a"
	case has(0, "OggS"):
		return "audio/ogg", ".ogg"
	case has(0, "fLaC"):
		return "audio/flac", ".flac"
	case has(0, "RIFF") && has(8, "WAVE"):
		return "audio/wav", ".wav"
	case len(start) > 1 && start[0] == 0xFF && start[1]&0xF6 == 0xF0:
		return "audio/aac", ".aac"
	case len(start) > 1 && start[0] == 0xFF && start[1]&0xE0 == 0xE0:
		return "audio/mpeg", ".mp3"
	}
	// Some MP3 files start with something else, which players skip.
	isMP3 := strings.HasPrefix(claimed, "audio/mpeg") || strings.HasPrefix(claimed, "audio/mp3")
	if isMP3 && http.DetectContentType(start) == "application/octet-stream" {
		return "audio/mpeg", ".mp3"
	}
	return "", ""
}
