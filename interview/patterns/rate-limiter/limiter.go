// Package limiter limits how often each client may do something.
package limiter

import "time"

// Limiter is a token bucket for each key. A bucket holds up to burst tokens, is full at the
// beginning, and gets rate tokens per second. All methods may be called at the same time.
type Limiter struct{}

// New returns a Limiter. rate and burst must be positive.
func New(rate float64, burst int) *Limiter {
	panic("TODO: implement New")
}

// Allow takes a token from the bucket of key, and reports whether there was one. If not, it
// takes nothing, and returns how long it will take until there is one.
//
// Tokens come continuously, and not once per second, and no part of one is lost between two
// calls.
func (l *Limiter) Allow(key string) (ok bool, wait time.Duration) {
	panic("TODO: implement Allow")
}

// Len returns the number of buckets in memory. A bucket that is full again is no different
// from one that does not exist. Such buckets do not pile up: there are never more than twice
// as many buckets as are not full, plus 1000. Nobody has to call anything for that.
func (l *Limiter) Len() int {
	panic("TODO: implement Len")
}
