// Package limiter is the answer.
package limiter

import (
	"math"
	"sync"
	"time"
)

// Limiter is a token bucket for each key.
type Limiter struct {
	rate, burst float64

	mu      sync.Mutex
	buckets map[string]bucket
	sweep   int // look for full buckets when there are this many
}

// bucket has the tokens that were there at a certain moment. How many there are now follows
// from the time, so no bucket needs a goroutine or a timer.
type bucket struct {
	tokens float64
	at     time.Time
}

const minSweep = 1000

// New returns a Limiter.
func New(rate float64, burst int) *Limiter {
	return &Limiter{rate: rate, burst: float64(burst), buckets: make(map[string]bucket), sweep: minSweep}
}

func (l *Limiter) tokens(b bucket, now time.Time) float64 {
	return min(l.burst, b.tokens+now.Sub(b.at).Seconds()*l.rate)
}

// Allow takes a token from the bucket of key.
func (l *Limiter) Allow(key string) (ok bool, wait time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	tokens := l.burst
	b, known := l.buckets[key]
	if known {
		tokens = l.tokens(b, now)
	}
	if tokens < 1 {
		// Nothing changes, so the part of a token that is there stays exact.
		return false, time.Duration(math.Ceil((1 - tokens) / l.rate * float64(time.Second)))
	}
	if !known && len(l.buckets) >= l.sweep {
		l.sweepLocked(now)
	}
	l.buckets[key] = bucket{tokens - 1, now}
	return true, 0
}

// sweepLocked forgets the buckets that are full. The next time comes when there are twice as
// many as now. So each Allow pays for a constant number of steps, on average.
func (l *Limiter) sweepLocked(now time.Time) {
	for key, b := range l.buckets {
		if l.tokens(b, now) >= l.burst {
			delete(l.buckets, key)
		}
	}
	l.sweep = max(minSweep, 2*len(l.buckets))
}

// Len returns the number of buckets in memory.
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
