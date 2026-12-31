// Package directory finds podcasts with Podcast Index (podcastindex.org).
package directory

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"podfish/api/feeds"
)

const (
	maxResponseSize = 5 * 1024 * 1024
	maxResults      = 60
	timeout         = 15 * time.Second
)

var (
	ErrNotFound    = errors.New("podcast is not in the directory")
	ErrUnavailable = errors.New("directory is unavailable")
)

type Podcast struct {
	ID       int64  `json:"id"`
	RSS      string `json:"rss"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	ImageURL string `json:"image_url"`
}

type Directory struct {
	client *http.Client
	key    string
	secret string
	url    string
}

// New returns nil without a key, since the directory is optional.
func New(client *http.Client, url, key, secret string) *Directory {
	if key == "" {
		return nil
	}
	return &Directory{client: client, key: key, secret: secret, url: url}
}

func (d *Directory) Search(ctx context.Context, words string) ([]Podcast, error) {
	var res struct {
		Feeds []feed `json:"feeds"`
	}
	params := url.Values{"q": {words}, "max": {strconv.Itoa(maxResults)}}
	if err := d.request(ctx, "/search/byterm", params, nil, &res); err != nil {
		return nil, err
	}
	return usable(res.Feeds), nil
}

func (d *Directory) Get(ctx context.Context, id int64) (Podcast, error) {
	var res struct {
		Feed json.RawMessage `json:"feed"`
	}
	if err := d.request(ctx, "/podcasts/byfeedid", url.Values{"id": {strconv.FormatInt(id, 10)}}, nil, &res); err != nil {
		return Podcast{}, err
	}
	// It's an empty list instead of an object when there's no such podcast.
	var found feed
	if json.Unmarshal(res.Feed, &found) != nil || found.ID == 0 {
		return Podcast{}, ErrNotFound
	}
	return found.podcast(), nil
}

type feed struct {
	ID      int64  `json:"id"`
	GUID    string `json:"podcastGuid"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Artwork string `json:"artwork"`
	Image   string `json:"image"`
	Dead    int    `json:"dead"`
}

func (f feed) podcast() Podcast {
	image := feeds.HTTPURL(f.Artwork)
	if image == "" {
		image = feeds.HTTPURL(f.Image)
	}
	return Podcast{
		ID:       f.ID,
		RSS:      feeds.HTTPURL(f.URL),
		Title:    feeds.PlainText(f.Title),
		Author:   feeds.PlainText(f.Author),
		ImageURL: image,
	}
}

// usable leaves out podcasts that can't be added.
func usable(found []feed) []Podcast {
	podcasts := []Podcast{}
	seen := map[string]bool{}
	for _, item := range found {
		podcast := item.podcast()
		if podcast.RSS == "" || podcast.Title == "" || item.Dead != 0 || seen[podcast.RSS] {
			continue
		}
		seen[podcast.RSS] = true
		podcasts = append(podcasts, podcast)
	}
	return podcasts
}

// request never keeps responses, because Podcast Index asks us not to. The input is optional.
func (d *Directory) request(ctx context.Context, path string, params url.Values, input, result any) error {
	address := d.url + path + "?" + params.Encode()
	body, err := d.fetch(ctx, address, input)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, result); err != nil {
		log.Print("Podcast Index sent a response that we don't understand")
		return ErrUnavailable
	}
	return nil
}

// fetch never logs the address, because it has what someone searched for.
func (d *Directory) fetch(ctx context.Context, address string, input any) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	method, data := http.MethodGet, []byte(nil)
	if input != nil {
		var err error
		if data, err = json.Marshal(input); err != nil {
			return nil, err
		}
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	now := strconv.FormatInt(time.Now().Unix(), 10)
	sum := sha1.Sum([]byte(d.key + d.secret + now)) // This is how they check the key.
	req.Header.Set("Authorization", hex.EncodeToString(sum[:]))
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Auth-Date", now)
	req.Header.Set("X-Auth-Key", d.key)

	res, err := d.client.Do(req)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		log.Print("Podcast Index turned down our key. Check PODCAST_INDEX_KEY, PODCAST_INDEX_SECRET, and this computer's clock.")
		return nil, ErrUnavailable
	case res.StatusCode != http.StatusOK:
		log.Printf("Podcast Index responded with HTTP %d", res.StatusCode)
		return nil, ErrUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil || len(body) > maxResponseSize {
		return nil, ErrUnavailable
	}
	return body, nil
}
