package middleware

import (
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func LimitBody(bytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bytes)
	}
}

// RateLimit counts requests in memory, so restarting the server resets it.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	counts := map[string]int{}
	resetAt := time.Now().Add(window)

	return func(c *gin.Context) {
		mu.Lock()
		if now := time.Now(); now.After(resetAt) {
			clear(counts)
			resetAt = now.Add(window)
		}
		key := clientKey(c.ClientIP())
		counts[key]++
		exceeded := counts[key] > limit
		mu.Unlock()

		if exceeded {
			Abort(c, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
		}
	}
}

// One IPv6 customer usually has a whole /64 to themselves.
func clientKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Unmap().Is4() {
		return ip
	}
	prefix, _ := addr.WithZone("").Prefix(64)
	return prefix.String()
}
