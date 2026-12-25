// Package breaker stops calling what does not work.
package breaker

import (
	"context"
	"errors"
	"time"
)

// ErrOpen is returned without calling anything.
var ErrOpen = errors.New("breaker: open")

// Breaker guards calls to one service. All methods may be called at the same time.
//
//   - Closed: all calls go through. After threshold failures in a row, it opens.
//   - Open: no call goes through. After cooldown, it is half-open.
//   - Half-open: one call goes through as a probe, and all others get ErrOpen. If the probe
//     succeeds, the breaker closes. If it fails, it opens again, for another cooldown.
type Breaker struct{}

// New returns a closed Breaker. failed says whether an error counts as a failure of the
// service. "Not found" does not. nil means that every error counts.
func New(threshold int, cooldown time.Duration, failed func(error) bool) *Breaker {
	panic("TODO: implement New")
}

// Do calls f, unless the breaker is open, and returns its error.
//
// If ctx has ended when f returns an error, the call says nothing about the service, and does
// not count. A probe that says nothing leaves its place to the next one. A panic in f counts
// as a failure, and goes on to the caller.
//
// Calls that began before the breaker opened change nothing any more when they end.
func (b *Breaker) Do(ctx context.Context, f func(context.Context) error) error {
	panic("TODO: implement Do")
}
