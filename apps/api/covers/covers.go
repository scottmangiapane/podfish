// Package covers keeps small copies of cover images, since feeds often have
// ones that are several megabytes.
package covers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"golang.org/x/sync/singleflight"
)

const (
	concurrency = 4
	jpegQuality = 80
	maxFileSize = 15 * 1024 * 1024
	maxPixels   = 4096 * 4096 // Decoding takes up to 8 bytes for each.
	size        = 600

	keepUnused  = 30 * 24 * time.Hour
	retryAfter  = time.Hour
	touchPeriod = 24 * time.Hour
)

var ErrUnavailable = errors.New("cover is unavailable")

type Store struct {
	client *http.Client
	dir    string
	group  singleflight.Group
	// Shrinking can take over 100 MB of memory, so it only happens one at a time.
	shrinking sync.Mutex
	slots     chan struct{}
}

func NewStore(dir string, client *http.Client) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create cover directory: %w", err)
	}
	return &Store{client: client, dir: dir, slots: make(chan struct{}, concurrency)}, nil
}

// Get returns the path of the small copy of an image, making it first if needed.
func (s *Store) Get(ctx context.Context, url string) (string, error) {
	if url == "" {
		return "", ErrUnavailable
	}
	sum := sha256.Sum256([]byte(url))
	path := filepath.Join(s.dir, hex.EncodeToString(sum[:])+".jpg")
	if done, err := check(path); done {
		return path, err
	}

	// Others may be waiting for the same cover, so it's made even if this request is canceled.
	result := s.group.DoChan(path, func() (any, error) {
		s.slots <- struct{}{}
		defer func() { <-s.slots }()
		if done, err := check(path); done {
			return nil, err
		}
		data, err := s.create(url)
		if err != nil {
			// An empty file stands for a failure, so that it isn't retried right away.
			return nil, errors.Join(ErrUnavailable, err, s.write(path, nil))
		}
		return nil, s.write(path, data)
	})
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-result:
		return path, res.Err
	}
}

// check reports whether there's nothing left to do for a cover.
func check(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, nil
	}
	age := time.Since(info.ModTime())
	if info.Size() == 0 {
		return age < retryAfter, ErrUnavailable
	}
	if age > touchPeriod {
		now := time.Now()
		os.Chtimes(path, now, now) // DeleteUnused goes by this.
	}
	return true, nil
}

func (s *Store) create(url string) ([]byte, error) {
	res, err := s.client.Get(url)
	if err != nil {
		return nil, errors.New("unable to reach image") // The original error has the URL, which may be private.
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image responded with HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxFileSize+1))
	if err != nil {
		return nil, errors.New("unable to download image")
	}
	if len(data) > maxFileSize {
		return nil, errors.New("image file is too large")
	}
	s.shrinking.Lock()
	defer s.shrinking.Unlock()
	return shrink(data)
}

func shrink(data []byte) (_ []byte, err error) {
	// A bug in a decoder shouldn't let a broken image take the server down.
	defer func() {
		if recover() != nil {
			err = errors.New("image is broken")
		}
	}()

	// A tiny file can claim to be enormous, so check before decoding it.
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxPixels/config.Height {
		return nil, errors.New("image dimensions are too large")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	scale := min(1, float64(size)/float64(max(bounds.Dx(), bounds.Dy())))
	width := max(1, int(float64(bounds.Dx())*scale))
	height := max(1, int(float64(bounds.Dy())*scale))
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	// JPEG has no transparency.
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// write uses a temporary file so that nobody can read a half-written cover.
func (s *Store) write(path string, data []byte) error {
	file, err := os.CreateTemp(s.dir, "new-*")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}

// DeleteUnused removes covers that nobody has looked at in a while.
func (s *Store) DeleteUnused() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.IsDir() || time.Since(info.ModTime()) < keepUnused {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
