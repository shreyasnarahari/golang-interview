// Package reconcile runs a function for keys that have changed.
package reconcile

import (
	"context"
	"time"
)

// Queue calls a function for each key that was added. All methods may be called at the same
// time, also from within the function.
//
//  1. After Add(key), there is a run for key that begins later than that.
//  2. Many calls of Add for the same key, before its run begins, lead to one run.
//  3. There are never two runs for the same key at the same time. If a key is added while it
//     runs, there is exactly one more run afterwards.
//  4. If the function returns an error or panics, the key runs again: after backoff, and then
//     twice as long each time, up to 100 times backoff. An Add does not wait for that. A run
//     without an error, and only that, sets the pause back to backoff.
type Queue struct{}

// New returns a Queue. reconcile is called by up to workers goroutines at once.
func New(workers int, backoff time.Duration, reconcile func(ctx context.Context, key string) error) *Queue {
	panic("TODO: implement New")
}

// Add says that something about key has changed. It never blocks for long, and may be called
// before Run.
func (q *Queue) Add(key string) {
	panic("TODO: implement Add")
}

// Run works until ctx ends, and returns when the last run has ended. It is called once. The
// context of the runs ends with ctx.
func (q *Queue) Run(ctx context.Context) {
	panic("TODO: implement Run")
}
