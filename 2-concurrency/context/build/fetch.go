// Package fetch gets many resources at once from a service that is not reliable.
//
//  1. At most Parallel requests are in flight, counted over all calls of Fetch
//     together. A resource that waits for its next attempt does not count.
//  2. When the caller's context ends, everything stops: requests, waiting for a
//     free place, and the pauses between attempts.
//  3. An attempt is repeated if it reached AttemptTimeout, or if Retryable says so.
//     Nothing else is repeated. There are at most MaxAttempts attempts.
//  4. The pause before the k-th repetition is random, between 0 and
//     BaseDelay·2^(k-1), but never longer than MaxDelay.
//  5. The error says who is responsible: it matches the cause of the caller's
//     context, or ErrDeadline (Timeout was reached), or ErrAttemptTimeout (the last
//     attempt was too slow), or the error of the request.
//  6. The results have the order of the names. When one resource fails for good,
//     Fetch stops the others and returns that error. The timeout of one attempt has
//     no effect on other resources.
package fetch

import (
	"context"
	"errors"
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

// Fetcher gets resources. It is safe for concurrent use.
type Fetcher struct{}

// New returns a Fetcher that uses get for a single request. get obeys its context.
func New(get func(ctx context.Context, name string) (string, error), o Options) *Fetcher {
	panic("TODO: implement New")
}

// Fetch gets all of the named resources.
func (f *Fetcher) Fetch(ctx context.Context, names []string) ([]string, error) {
	panic("TODO: implement Fetch")
}
