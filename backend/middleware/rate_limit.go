package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	remaining int
	expiresAt time.Time
}

var rateBuckets = struct {
	sync.Mutex
	buckets map[string]*bucket
}{buckets: make(map[string]*bucket)}

func RateLimiter(maxRequests, windowSeconds int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		rateBuckets.Lock()
		b, ok := rateBuckets.buckets[key]
		if !ok || time.Now().After(b.expiresAt) {
			b = &bucket{remaining: maxRequests, expiresAt: time.Now().Add(time.Duration(windowSeconds) * time.Second)}
			rateBuckets.buckets[key] = b
		}
		if b.remaining <= 0 {
			rateBuckets.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		b.remaining--
		rateBuckets.Unlock()
		c.Header("X-RateLimit-Remaining", strconv.Itoa(b.remaining))
		c.Next()
	}
}
