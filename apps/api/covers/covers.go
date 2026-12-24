// Package covers keeps our own copies of cover images. The originals are often
// several megabytes, and loading them would tell their hosts who is listening.
package covers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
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

	keepUnused  = 30 * 24 * time.Hour
	retryAfter  = time.Hour
	touchPeriod = 24 * time.Hour
)

// Size is the longest side of a copy, in pixels.
type Size int

const (
	Small Size = 600
	Large Size = 1200
)

var ErrUnavailable = errors.New("cover is unavailable")

type Store struct {
	client *http.Client
	dir    string
	group  singleflight.Group
	// Shrinking can take a lot of memory, so it only happens one at a time.
	shrinking sync.Mutex
	slots     chan struct{}
}

func NewStore(dir string, client *http.Client) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create cover directory: %w", err)
	}
	return &Store{client: client, dir: dir, slots: make(chan struct{}, concurrency)}, nil
}

// Get returns the path of our copy of an image, making it first if needed.
func (s *Store) Get(ctx context.Context, url string, size Size) (string, error) {
	if url == "" {
		return "", ErrUnavailable
	}
	sum := sha256.Sum256([]byte(url))
	path := filepath.Join(s.dir, fmt.Sprintf("%x-%d.jpg", sum, size))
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
		data, err := s.create(url, size)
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

func (s *Store) create(url string, size Size) ([]byte, error) {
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
	return shrink(data, size)
}

func shrink(data []byte, size Size) (_ []byte, err error) {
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

	longest := max(config.Width, config.Height)
	// Most of the work is done by averaging, which needs far less memory than the
	// scaler. Only the scaler can do the rest, and it gives sharper results.
	dst := average(src, max(1, longest/int(size)))
	bounds := dst.Bounds()
	if longest = max(bounds.Dx(), bounds.Dy()); longest > int(size) {
		width := max(1, bounds.Dx()*int(size)/longest)
		height := max(1, bounds.Dy()*int(size)/longest)
		scaled := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(scaled, scaled.Bounds(), dst, bounds, draw.Src, nil)
		dst = scaled
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// average turns each square of pixels into one. It also replaces transparency
// with white, since JPEG doesn't have any.
func average(src image.Image, factor int) *image.RGBA {
	bounds := src.Bounds()
	width, height := max(1, bounds.Dx()/factor), max(1, bounds.Dy()/factor)
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	strip := image.NewRGBA(image.Rect(0, 0, width*factor, factor))
	for y := range height {
		draw.Draw(strip, strip.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(strip, strip.Bounds(), src, bounds.Min.Add(image.Pt(0, y*factor)), draw.Over)
		for x := range width {
			var sum [4]int
			for row := range factor {
				start := strip.PixOffset(x*factor, row)
				for i, value := range strip.Pix[start : start+4*factor] {
					sum[i%4] += int(value)
				}
			}
			pixel := dst.Pix[dst.PixOffset(x, y):]
			for i := range sum {
				pixel[i] = uint8((sum[i] + factor*factor/2) / (factor * factor))
			}
		}
	}
	return dst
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
