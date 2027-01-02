package feeds

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"podfish/api/httpclient"
)

const maxFeedSize = 30 * 1024 * 1024

// Error has a message that's safe to show users. Other errors may contain feed
// URLs, which can include private tokens.
type Error struct{ message string }

func (e *Error) Error() string { return e.message }

var (
	errBlocked     = &Error{"That address is not allowed"}
	errInvalidURL  = &Error{"Feed URL is invalid"}
	errOnlyVideo   = &Error{"This podcast only has video episodes, which aren't supported"}
	errNotAFeed    = &Error{"That URL is not a valid podcast feed"}
	errTooLarge    = &Error{"Feed is too large"}
	errUnreachable = &Error{"Unable to reach that feed"}
)

type response struct {
	body         []byte
	etag         string
	lastModified string
	movedTo      string // the feed's new address, if it has one
	notModified  bool
}

// NormalizeURL returns a feed's address the way that it's saved.
func NormalizeURL(input string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(input))
	if err != nil || u.Hostname() == "" || len(input) > 2048 {
		return "", errInvalidURL
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errInvalidURL
	}
	return u.String(), nil
}

func fetch(ctx context.Context, client *http.Client, rss, etag, lastModified string) (*response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rss, nil)
	if err != nil {
		return nil, errInvalidURL
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}

	client, movedTo := watchMoves(client)
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, httpclient.ErrBlocked) {
			return nil, errBlocked
		}
		return nil, errUnreachable
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotModified {
		return &response{etag: etag, lastModified: lastModified, movedTo: movedTo(), notModified: true}, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, &Error{fmt.Sprintf("Feed responded with HTTP %d", res.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxFeedSize+1))
	if err != nil {
		return nil, errUnreachable
	}
	if len(body) > maxFeedSize {
		return nil, errTooLarge
	}
	return &response{
		body:         body,
		etag:         res.Header.Get("ETag"),
		lastModified: res.Header.Get("Last-Modified"),
		movedTo:      movedTo(),
	}, nil
}
