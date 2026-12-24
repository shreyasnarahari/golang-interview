// Package fetch is the reference solution.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

// Errors that tell apart the time limits of a Fetcher.
var (
	ErrDeadline       = errors.New("fetch: overall time limit reached")
	ErrAttemptTimeout = errors.New("fetch: attempt took too long")
)

// Options configure a Fetcher. All fields are required.
type Options struct {
	Parallel            int
	Timeout             time.Duration // for a whole call of Fetch
	AttemptTimeout      time.Duration
	MaxAttempts         int
	BaseDelay, MaxDelay time.Duration
	Retryable           func(error) bool
}

// Fetcher gets resources.
type Fetcher struct {
	get   func(ctx context.Context, name string) (string, error)
	o     Options
	slots chan struct{} // belongs to the Fetcher, so that all calls share it
}

// New returns a Fetcher that uses get for a single request.
func New(get func(ctx context.Context, name string) (string, error), o Options) *Fetcher {
	return &Fetcher{get: get, o: o, slots: make(chan struct{}, o.Parallel)}
}

// Fetch gets all of the named resources.
func (f *Fetcher) Fetch(ctx context.Context, names []string) ([]string, error) {
	ctx, stop := context.WithTimeoutCause(ctx, f.o.Timeout, ErrDeadline)
	defer stop()
	// The first thing that ends this context is its cause: the caller, the
	// deadline, or the first resource that failed. So the cause is the answer.
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([]string, len(names))
	var failed atomic.Bool
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			val, err := f.fetchOne(ctx, name)
			if err != nil {
				cancel(fmt.Errorf("%s: %w", name, err))
				failed.Store(true)
				return
			}
			results[i] = val
		})
	}
	wg.Wait()
	if failed.Load() {
		return nil, context.Cause(ctx)
	}
	return results, nil
}

// fetchOne repeats the attempts for one resource.
func (f *Fetcher) fetchOne(ctx context.Context, name string) (string, error) {
	for k := 1; ; k++ {
		val, err := f.attempt(ctx, name)
		if err == nil {
			return val, nil
		}
		if ctx.Err() != nil {
			return "", context.Cause(ctx)
		}
		if k >= f.o.MaxAttempts || !errors.Is(err, ErrAttemptTimeout) && !f.o.Retryable(err) {
			return "", err
		}
		select {
		case <-time.After(f.pause(k)):
		case <-ctx.Done():
			return "", context.Cause(ctx)
		}
	}
}

// attempt waits for a free place and makes one request.
func (f *Fetcher) attempt(ctx context.Context, name string) (string, error) {
	select {
	case f.slots <- struct{}{}:
		defer func() { <-f.slots }()
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}
	ctx, cancel := context.WithTimeoutCause(ctx, f.o.AttemptTimeout, ErrAttemptTimeout)
	defer cancel()
	val, err := f.get(ctx, name)
	if err != nil && ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		err = context.Cause(ctx)
	}
	return val, err
}

// pause returns the random pause before the k-th repetition.
func (f *Fetcher) pause(k int) time.Duration {
	limit := f.o.MaxDelay
	// BaseDelay<<(k-1) overflows for a large k, so compare in the other direction.
	if shift := k - 1; shift < 63 && f.o.BaseDelay <= f.o.MaxDelay>>shift {
		limit = f.o.BaseDelay << shift
	}
	return rand.N(limit + 1)
}
