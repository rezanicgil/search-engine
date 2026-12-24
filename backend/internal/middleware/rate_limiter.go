// rate_limiter.go - In-memory request limit per IP address
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// bucket holds the requests one client has left. It refills from the time that
// has passed, so an idle client needs no goroutine or timer.
type bucket struct {
	tokens float64
	last   time.Time
}

type ipLimiter struct {
	mu        sync.Mutex
	perMinute float64
	buckets   map[string]*bucket
	lastSweep time.Time
}

func newIPLimiter(perMinute int) *ipLimiter {
	return &ipLimiter{perMinute: float64(perMinute), buckets: make(map[string]*bucket)}
}

func (l *ipLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// After a quiet minute a bucket is full again, the same as a new one.
	if now.Sub(l.lastSweep) >= time.Minute {
		for key, b := range l.buckets {
			if now.Sub(b.last) >= time.Minute {
				delete(l.buckets, key)
			}
		}
		l.lastSweep = now
	}

	b, ok := l.buckets[ip]
	if !ok {
		b = &bucket{tokens: l.perMinute, last: now}
		l.buckets[ip] = b
	}
	b.tokens = min(l.perMinute, b.tokens+now.Sub(b.last).Minutes()*l.perMinute)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// RateLimiterConfig controls how the rate limiter behaves.
type RateLimiterConfig struct {
	RequestsPerMinute int
}

// NewIPRateLimiterMiddleware limits requests per IP address.
// Default: 60 req/min per IP.
func NewIPRateLimiterMiddleware(cfg RateLimiterConfig) gin.HandlerFunc {
	if cfg.RequestsPerMinute <= 0 {
		cfg.RequestsPerMinute = 60
	}
	limiter := newIPLimiter(cfg.RequestsPerMinute)

	return func(c *gin.Context) {
		if !limiter.allow(c.ClientIP(), time.Now()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "rate limit exceeded",
				"message": "Too many requests, please try again later.",
			})
			return
		}
		c.Next()
	}
}
