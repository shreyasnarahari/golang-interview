// Package limiter is the repaired version.
package limiter

import (
	"sync"
	"time"
)

// Limiter is a token bucket for each client. It is safe for concurrent use.
type Limiter struct {
	limit float64
	rate  float64 // tokens per nanosecond

	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// New returns a limiter for limit requests per interval.
func New(limit int, interval time.Duration) *Limiter {
	return &Limiter{
		limit:   float64(limit),
		rate:    float64(limit) / float64(interval),
		buckets: make(map[string]*bucket),
	}
}

// refilled returns the tokens of b at the time now.
func (l *Limiter) refilled(b *bucket, now time.Time) float64 {
	return min(l.limit, b.tokens+float64(now.Sub(b.lastSeen))*l.rate)
}

// Allow reports whether the client may make a request now.
func (l *Limiter) Allow(client string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[client]
	if !ok {
		b = &bucket{tokens: l.limit, lastSeen: now}
		l.buckets[client] = b
	}
	b.tokens = l.refilled(b, now)
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// EvictIdle forgets clients that have not been seen for longer than maxIdle, and
// returns how many. A client whose bucket is not full yet has to be remembered: a
// forgotten one comes back as a new one, with a full bucket.
func (l *Limiter) EvictIdle(maxIdle time.Duration) int {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	evicted := 0
	for client, b := range l.buckets {
		if now.Sub(b.lastSeen) > maxIdle && l.refilled(b, now) >= l.limit {
			delete(l.buckets, client)
			evicted++
		}
	}
	return evicted
}

// Clients returns how many clients the limiter remembers.
func (l *Limiter) Clients() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
