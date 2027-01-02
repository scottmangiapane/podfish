package library

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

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

	folder, err := l.folder(job.PodcastID)
	if err != nil {
		return nil, err
	}
	name, err := reserveName(root, audioName(folder, job.EpisodeID, job.Title, job.PublishedAt), extension, job.Path)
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
