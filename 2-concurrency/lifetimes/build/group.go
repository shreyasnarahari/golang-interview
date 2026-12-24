// Package group runs related functions concurrently and gives them one owner.
//
//  1. Wait returns only after every function passed to Go has returned, whatever
//     happened to the others.
//  2. Wait returns the first error, in time. That error is also the cause of the
//     context that WithContext returned, which ends as soon as it occurs. The
//     context ends at the latest when Wait returns.
//  3. After SetLimit(n), at most n functions run at once, and Go blocks while n
//     are running.
//  4. If a function panics, the context ends, and Wait panics with the same value,
//     on the goroutine that called it. A panic comes before an error.
package group

import "context"

// Group is a set of goroutines that belong together. The zero value is ready to
// use, has no limit, and does not cancel anything.
type Group struct{}

// WithContext returns a new Group and a context derived from ctx.
func WithContext(ctx context.Context) (*Group, context.Context) {
	panic("TODO: implement WithContext")
}

// SetLimit limits how many functions run at once. Call it before the first Go.
func (g *Group) SetLimit(n int) {
	panic("TODO: implement SetLimit")
}

// Go calls f on a new goroutine. It must not be called after Wait.
func (g *Group) Go(f func() error) {
	panic("TODO: implement Go")
}

// Wait waits for all functions and returns the first error.
func (g *Group) Wait() error {
	panic("TODO: implement Wait")
}
