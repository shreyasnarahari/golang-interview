// Package breaker is the repaired version.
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
	halfOpen // a probe is on its way
)

// Breaker is a circuit breaker. It is safe for concurrent use.
type Breaker struct {
	threshold int
	pause     time.Duration

	mu       sync.Mutex
	state    state
	failures int // in a row
	openedAt time.Time
}

// New returns a closed breaker.
func New(threshold int, pause time.Duration) *Breaker {
	return &Breaker{threshold: threshold, pause: pause}
}

// Do calls f, unless the breaker is open.
func (b *Breaker) Do(f func() error) error {
	probe, ok := b.enter()
	if !ok {
		return ErrOpen
	}
	err := errors.New("breaker: the call did not return")
	defer func() { b.leave(probe, err) }() // also if f panics
	err = f()
	return err
}

// enter decides whether a call may go through, and whether it is the probe.
func (b *Breaker) enter() (probe, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case closed:
		return false, true
	case open:
		if time.Since(b.openedAt) >= b.pause {
			b.state = halfOpen // whoever comes next finds this state
			return true, true
		}
	}
	return false, false
}

func (b *Breaker) leave(probe bool, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !probe && b.state != closed {
		return // a late answer from before the outage says nothing about now
	}
	if err == nil {
		b.state, b.failures = closed, 0
		return
	}
	b.failures++
	if probe || b.failures >= b.threshold {
		b.state, b.openedAt = open, time.Now()
	}
}
