// Package httpclient makes requests to servers that we don't trust.
package httpclient

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"syscall"
	"time"
)

var ErrBlocked = errors.New("address is not allowed")

// New makes a client for URLs that come from users or feeds. The only private
// addresses it can reach are the ones it's given.
func New(allowed ...netip.Prefix) *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		// This runs after DNS resolution on the exact address being dialed, so
		// neither redirects nor DNS tricks can reach the server's own network.
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return ErrBlocked
			}
			addr := addrPort.Addr().Unmap()
			isAllowed := slices.ContainsFunc(allowed, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
			if !isAllowed && !isPublic(addr) {
				return ErrBlocked
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &transport{&http.Transport{
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConns:          20,
			ResponseHeaderTimeout: 20 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
		}},
	}
}

type transport struct{ http.RoundTripper }

// RoundTrip says who's asking, because some hosts turn away Go's default name.
func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", "Podfish")
	return t.RoundTripper.RoundTrip(req)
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
