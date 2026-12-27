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

// RateLimit is for requests from people who may not be signed in.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return rateLimit(limit, window, func(c *gin.Context) string { return clientKey(c.ClientIP()) })
}

// RateLimitUser has to come after RequireAuth.
func RateLimitUser(limit int, window time.Duration) gin.HandlerFunc {
	return rateLimit(limit, window, GetUserID)
}

// rateLimit counts requests in memory, so restarting the server resets it.
func rateLimit(limit int, window time.Duration, keyOf func(*gin.Context) string) gin.HandlerFunc {
	var mu sync.Mutex
	counts := map[string]int{}
	resetAt := time.Now().Add(window)

	return func(c *gin.Context) {
		mu.Lock()
		if now := time.Now(); now.After(resetAt) {
			clear(counts)
			resetAt = now.Add(window)
		}
		key := keyOf(c)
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
