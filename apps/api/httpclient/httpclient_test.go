package httpclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestIsPublic(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "172.17.0.2", "192.168.1.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "224.0.0.1", "::1", "::", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "2002:7f00:1::"} {
		if isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s should be blocked", ip)
		}
	}
	for _, ip := range []string{"1.1.1.1", "172.32.0.1", "2606:4700:4700::1111"} {
		if !isPublic(netip.MustParseAddr(ip)) {
			t.Errorf("%s should be allowed", ip)
		}
	}
}

func TestBlocksPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request reached a private server")
	}))
	defer server.Close()
	_, port, _ := strings.Cut(strings.TrimPrefix(server.URL, "http://"), ":")

	client := New()
	for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "[::ffff:127.0.0.1]", "0.0.0.0"} {
		_, err := client.Get("http://" + host + ":" + port)
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("%s: got %v, want blocked", host, err)
		}
	}
}

func TestOnlyReachesAllowedPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name := r.UserAgent(); name != "Podfish" {
			t.Errorf("got user agent %q", name)
		}
	}))
	defer server.Close()
	for allowed, want := range map[string]error{"127.0.0.1/32": nil, "127.0.0.0/8": nil, "127.0.0.2/32": ErrBlocked, "192.168.0.0/16": ErrBlocked} {
		client := New(netip.MustParsePrefix(allowed))
		if _, err := client.Get(server.URL); !errors.Is(err, want) {
			t.Errorf("allowing %s: got %v, want %v", allowed, err, want)
		}
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestBlocksRedirectsToPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request reached a private server")
	}))
	defer server.Close()

	client := New()
	transport := client.Transport
	client.Transport = roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "public.example.com" {
			return transport.RoundTrip(req)
		}
		header := http.Header{"Location": {server.URL}}
		return &http.Response{StatusCode: http.StatusFound, Header: header, Body: http.NoBody, Request: req}, nil
	})
	if _, err := client.Get("https://public.example.com/feed"); !errors.Is(err, ErrBlocked) {
		t.Errorf("got %v, want blocked", err)
	}
}
