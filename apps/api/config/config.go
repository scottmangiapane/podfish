package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address          string
	APIDocs          bool
	DatabasePath     string
	FeedPollInterval time.Duration
	PodcastsDir      string
	PrivateFeeds     []netip.Prefix
	PublicURL        string
	TrustedProxies   []string
	WebDir           string
	WebOrigin        string
}

func (c Config) UsesTLS() bool { return strings.HasPrefix(c.PublicURL, "https://") }

func Load() (Config, error) {
	var errs []string
	str := func(key, fallback string) string {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" {
			return val
		}
		return fallback
	}
	boolean := func(key string, fallback bool) bool {
		val, err := strconv.ParseBool(str(key, strconv.FormatBool(fallback)))
		if err != nil {
			errs = append(errs, key+" must be true or false")
		}
		return val
	}
	positive := func(key string, fallback int) int {
		val, err := strconv.Atoi(str(key, strconv.Itoa(fallback)))
		if err != nil || val <= 0 {
			errs = append(errs, key+" must be a positive number")
		}
		return val
	}

	cfg := Config{
		Address:          str("ADDRESS", ":8080"),
		APIDocs:          boolean("API_DOCS", false),
		DatabasePath:     str("DATABASE_PATH", "data/app.db"),
		FeedPollInterval: time.Duration(positive("FEED_POLL_INTERVAL", 60)) * time.Minute,
		PodcastsDir:      str("PODCASTS_DIR", "data/podcasts"),
		PublicURL:        strings.TrimRight(str("PUBLIC_URL", "http://localhost:8080"), "/"),
		WebDir:           str("WEB_DIR", ""),
		WebOrigin:        strings.TrimRight(str("WEB_ORIGIN", ""), "/"),
	}
	if proxies := str("TRUSTED_PROXIES", ""); proxies != "" {
		for proxy := range strings.SplitSeq(proxies, ",") {
			cfg.TrustedProxies = append(cfg.TrustedProxies, strings.TrimSpace(proxy))
		}
	}

	if addresses := str("PRIVATE_FEEDS", ""); addresses != "" {
		for address := range strings.SplitSeq(addresses, ",") {
			prefix, err := parseAddresses(strings.TrimSpace(address))
			if err != nil {
				errs = append(errs, "PRIVATE_FEEDS must be IP addresses or ranges, such as 192.168.1.50 or 192.168.1.0/24")
				break
			}
			cfg.PrivateFeeds = append(cfg.PrivateFeeds, prefix)
		}
	}

	if u, err := url.Parse(cfg.PublicURL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		errs = append(errs, "PUBLIC_URL must be an http or https URL")
	}
	if len(errs) > 0 {
		return cfg, fmt.Errorf("invalid configuration: %s", strings.Join(errs, "; "))
	}
	return cfg, nil
}

// parseAddresses accepts a single address or a range.
func parseAddresses(input string) (netip.Prefix, error) {
	if addr, err := netip.ParseAddr(input); err == nil {
		addr = addr.Unmap()
		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}
	prefix, err := netip.ParsePrefix(input)
	return prefix.Masked(), err
}
