package middleware

import (
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger logs method, path, status and latency for every request.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("[%s] %s %s %d %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Status(),
			time.Since(start),
		)
	}
}

// ── Simple in-memory rate limiter ─────────────────────────────────────────────
// For production, replace with Redis-backed sliding window.

type ipBucket struct {
	count    int
	windowStart time.Time
}

var (
	mu      sync.Mutex
	buckets = map[string]*ipBucket{}
)

// RateLimit allows at most `limit` requests per `window` per IP.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		b, ok := buckets[ip]
		if !ok || now.Sub(b.windowStart) > window {
			buckets[ip] = &ipBucket{count: 1, windowStart: now}
			mu.Unlock()
			c.Next()
			return
		}
		b.count++
		if b.count > limit {
			mu.Unlock()
			c.AbortWithStatusJSON(429, gin.H{"error": "too many requests"})
			return
		}
		mu.Unlock()
		c.Next()
	}
}
