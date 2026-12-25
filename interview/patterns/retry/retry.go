// Package retry repeats calls that have failed.
package retry

import (
	"context"
	"errors"
	"time"
)

// Policy says how often and how fast to try again. All fields must be positive.
type Policy struct {
	Attempts int           // calls altogether, with the first one
	Base     time.Duration // the longest pause after the first failure
	Max      time.Duration // the longest pause ever
}

// Permanent wraps an error that will not go away. Do returns err itself then, without trying
// again.
func Permanent(err error) error {
	panic("TODO: implement Permanent")
}

// After wraps an error of a server that says when to come back. The next pause is then at
// least d, even if that is longer than Max.
func After(err error, d time.Duration) error {
	panic("TODO: implement After")
}

// ErrGaveUp is in the error of Do if all attempts have failed.
var ErrGaveUp = errors.New("retry: gave up")

// Do calls f until it succeeds.
//
//   - The pause after failure n is random between 0 and min(Max, Base * 2^(n-1)), with every
//     value equally likely ("full jitter").
//   - If ctx ends, Do returns at once, with an error that wraps the cause of ctx and the last
//     error of f. If ctx has ended before, f is not called.
//   - If the pause would last longer than ctx, there is no use in waiting: Do returns at once,
//     as if ctx had ended with DeadlineExceeded.
//   - After the last attempt, there is no pause. The error wraps ErrGaveUp and the last error.
func Do(ctx context.Context, p Policy, f func(ctx context.Context) error) error {
	panic("TODO: implement Do")
}
