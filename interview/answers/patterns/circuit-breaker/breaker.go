// Package breaker is the answer.
package breaker

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned without calling anything.
var ErrOpen = errors.New("breaker: open")

// Breaker guards calls to one service.
type Breaker struct {
	threshold int
	cooldown  time.Duration
	failed    func(error) bool

	mu       sync.Mutex
	failures int       // in a row, while it is closed
	until    time.Time // when it is half-open; zero while it is closed
	probing  bool
	// period changes with each opening and closing. A call remembers the one in which it
	// began, and counts only in that one.
	period int
}

// New returns a closed Breaker.
func New(threshold int, cooldown time.Duration, failed func(error) bool) *Breaker {
	if failed == nil {
		failed = func(error) bool { return true }
	}
	return &Breaker{threshold: threshold, cooldown: cooldown, failed: failed}
}

// Do calls f, unless the breaker is open, and returns its error.
func (b *Breaker) Do(ctx context.Context, f func(context.Context) error) (err error) {
	period, ok := b.enter()
	if !ok {
		return ErrOpen
	}
	outcome := failure // if f panics
	defer func() { b.leave(period, outcome) }()
	err = f(ctx) // without the lock
	switch {
	case err == nil || ctx.Err() == nil && !b.failed(err):
		outcome = success
	case ctx.Err() != nil:
		outcome = unknown
	}
	return err
}

type outcome int

const (
	success outcome = iota
	failure
	unknown
)

func (b *Breaker) enter() (period int, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.until.IsZero() {
		if b.probing || time.Now().Before(b.until) {
			return 0, false
		}
		b.probing = true
	}
	return b.period, true
}

func (b *Breaker) leave(period int, o outcome) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if period != b.period {
		return
	}
	probe := b.probing
	b.probing = false
	switch o {
	case success:
		b.failures = 0
		if probe {
			b.until = time.Time{}
			b.period++
		}
	case failure:
		if b.failures++; probe || b.failures >= b.threshold {
			b.failures = 0
			b.until = time.Now().Add(b.cooldown)
			b.period++
		}
	}
}
