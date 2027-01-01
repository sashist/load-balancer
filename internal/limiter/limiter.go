// Package limiter implements per-IP rate limiting using the token bucket algorithm.
package limiter

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// bucket implements a token bucket for a single client.
type bucket struct {
	tokens     float64
	capacity   float64
	refillRate float64
	lastRefill time.Time
}

// Allow reports whether one request can pass and consumes a token if so.
func (b *bucket) allow(now time.Time) bool {
	elapsed := now.Sub(b.lastRefill)
	b.tokens = min(b.capacity, b.tokens+elapsed.Seconds()*b.refillRate)
	b.lastRefill = now
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false

}

// Limiter manages per-IP token buckets safely across goroutines.
type Limiter struct {
	mu         sync.Mutex
	buckets    map[string]*bucket
	capacity   float64
	refillRate float64
	now        func() time.Time // for tests
}

// NewLimiter creates an empty Limiter.
func NewLimiter(capacity float64, refillRate float64) *Limiter {
	return &Limiter{buckets: make(map[string]*bucket), capacity: capacity, refillRate: refillRate, now: time.Now}
}

// Allow reports whether one request can pass and consumes a token if so.
func (l *Limiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	bucketObj, ok := l.buckets[ip]
	now := l.now()

	if !ok {
		bucketObj = &bucket{tokens: l.capacity, refillRate: l.refillRate, capacity: l.capacity, lastRefill: now}
		l.buckets[ip] = bucketObj
	}
	return bucketObj.allow(now)

}

// Middleware wraps next http.Handler with per-IP rate limiting.
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if !l.Allow(ip) {
			http.Error(w, http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
