// Package limiter limits how many requests each client may make.
//
//   - A client that has never been seen may make up to limit requests at once.
//   - After that, it gets back limit requests per interval, spread evenly.
//   - EvictIdle frees the memory of clients that have not been seen for maxIdle. It
//     never gives anybody more requests than the first two rules allow.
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
	b.tokens = min(l.limit, b.tokens+float64(now.Sub(b.lastSeen))*l.rate)
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// EvictIdle forgets clients that have not been seen for longer than maxIdle, and
// returns how many. The service calls it regularly.
func (l *Limiter) EvictIdle(maxIdle time.Duration) int {
	cutoff := time.Now().Add(-maxIdle)
	l.mu.Lock()
	defer l.mu.Unlock()
	evicted := 0
	for client, b := range l.buckets {
		if b.lastSeen.Before(cutoff) {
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
