// Package retry is the answer.
package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

// Policy says how often and how fast to try again.
type Policy struct {
	Attempts int           // calls altogether, with the first one
	Base     time.Duration // the longest pause after the first failure
	Max      time.Duration // the longest pause ever
}

type permanent struct{ err error }

func (p permanent) Error() string { return p.err.Error() }
func (p permanent) Unwrap() error { return p.err }

// Permanent wraps an error that will not go away.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanent{err}
}

type after struct {
	err error
	d   time.Duration
}

func (a after) Error() string { return a.err.Error() }
func (a after) Unwrap() error { return a.err }

// After wraps an error of a server that says when to come back.
func After(err error, d time.Duration) error {
	if err == nil {
		return nil
	}
	return after{err, d}
}

// ErrGaveUp is in the error of Do if all attempts have failed.
var ErrGaveUp = errors.New("retry: gave up")

// Do calls f until it succeeds.
func Do(ctx context.Context, p Policy, f func(ctx context.Context) error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	limit := min(p.Base, p.Max)
	for attempt := 1; ; attempt++ {
		err := f(ctx)
		if err == nil {
			return nil
		}
		if e, ok := errors.AsType[permanent](err); ok {
			return e.err
		}
		if attempt >= p.Attempts {
			return fmt.Errorf("%w after %d attempts: %w", ErrGaveUp, attempt, err)
		}
		pause := rand.N(limit + 1) // everybody comes back at another moment
		if e, ok := errors.AsType[after](err); ok {
			pause += e.d
		}
		limit = min(p.Max, 2*min(limit, p.Max/2+1)) // doubling first could overflow
		if end, ok := ctx.Deadline(); ok && time.Until(end) < pause {
			return fmt.Errorf("retry: no time for another attempt: %w: %w", context.DeadlineExceeded, err)
		}
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return fmt.Errorf("retry: %w: %w", context.Cause(ctx), err)
		}
	}
}
