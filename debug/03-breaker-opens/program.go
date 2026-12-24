// Package breaker stops calling a service that does not answer.
//
//   - Closed: all calls go through. After threshold failures in a row, it opens.
//   - Open: all calls fail with ErrOpen, for the length of the pause.
//   - Then a single call is let through as a probe, and all others still fail with
//     ErrOpen. If the probe succeeds, the breaker closes. If it fails, the breaker
//     stays open for another pause.
package breaker

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned for a call that was not let through.
var ErrOpen = errors.New("breaker: open")

type state int

const (
	closed state = iota
	open
	halfOpen
)

// Breaker is a circuit breaker. It is safe for concurrent use.
type Breaker struct {
	threshold int
	pause     time.Duration

	mu       sync.Mutex
	state    state
	failures int
	openedAt time.Time
}

// New returns a closed breaker.
func New(threshold int, pause time.Duration) *Breaker {
	return &Breaker{threshold: threshold, pause: pause}
}

// Do calls f, unless the breaker is open.
func (b *Breaker) Do(f func() error) error {
	b.mu.Lock()
	if b.state == open {
		if time.Since(b.openedAt) < b.pause {
			b.mu.Unlock()
			return ErrOpen
		}
		b.state = halfOpen
	}
	b.mu.Unlock()

	err := f()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.failures >= b.threshold {
			b.state = open
			b.openedAt = time.Now()
		}
		return err
	}
	if b.state == halfOpen {
		b.state = closed
		b.failures = 0
	}
	return nil
}
