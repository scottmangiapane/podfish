package feeds

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	fetchTimeout = 30 * time.Second
	maxFeedSize  = 30 * 1024 * 1024
)

// Error has a message that's safe to show users. Other errors may contain feed
// URLs, which can include private tokens.
type Error struct{ message string }

func (e *Error) Error() string { return e.message }

var (
	errBlocked     = &Error{"That address is not allowed"}
	errInvalidURL  = &Error{"Feed URL is invalid"}
	errNotAFeed    = &Error{"That URL is not a valid podcast feed"}
	errTooLarge    = &Error{"Feed is too large"}
	errUnreachable = &Error{"Unable to reach that feed"}
)

type response struct {
	body         []byte
	etag         string
	lastModified string
	notModified  bool
}

// NewClient makes a client for URLs that come from users or feeds. The only private
// addresses it can reach are the ones it's given.
func NewClient(allowed ...netip.Prefix) *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		// This runs after DNS resolution on the exact address being dialed, so
		// neither redirects nor DNS tricks can reach the server's own network.
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return errBlocked
			}
			addr := addrPort.Addr().Unmap()
			isAllowed := slices.ContainsFunc(allowed, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
			if !isAllowed && !isPublic(addr) {
				return errBlocked
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: fetchTimeout,
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConns:          20,
			ResponseHeaderTimeout: 20 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
		},
	}
}

var (
	publicIPv6 = netip.MustParsePrefix("2000::/3")

	// Ranges that aren't covered by the standard library's checks.
	blockedRanges = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("192.88.99.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("240.0.0.0/4"),
		netip.MustParsePrefix("2001::/23"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("2002::/16"),
		netip.MustParsePrefix("3fff::/20"),
	}
)

func isPublic(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	if addr.Is6() && !publicIPv6.Contains(addr) {
		return false
	}
	for _, blocked := range blockedRanges {
		if blocked.Contains(addr) {
			return false
		}
	}
	return true
}

func normalizeURL(input string) (string, error) {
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
	req.Header.Set("User-Agent", "Podfish")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}

	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, errBlocked) {
			return nil, errBlocked
		}
		return nil, errUnreachable
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotModified {
		return &response{etag: etag, lastModified: lastModified, notModified: true}, nil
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
	}, nil
}
