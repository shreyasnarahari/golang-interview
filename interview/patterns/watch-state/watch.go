// Package watch holds a value that changes, and wakes those who wait for a change.
package watch

import (
	"context"
	"errors"
)

// ErrClosed says that there will be no more changes.
var ErrClosed = errors.New("watch: closed")

// State is a value with a version. The first value has version 1, and each Set adds one. All
// methods may be called at the same time.
type State[T any] struct{}

// New returns a State with its first value.
func New[T any](v T) *State[T] {
	panic("TODO: implement New")
}

// Get returns the value and its version. It never blocks.
func (s *State[T]) Get() (T, uint64) {
	panic("TODO: implement Get")
}

// Set replaces the value, and returns the new version. After Close, it returns ErrClosed.
func (s *State[T]) Set(v T) (uint64, error) {
	panic("TODO: implement Set")
}

// Wait returns the current value and its version as soon as the version is at least min. That
// can be a later one, because nobody waits for the slow. If ctx ends before, it returns the
// error of ctx. If the State is closed and will never get there, it returns ErrClosed.
//
// A version that is there already is returned even if ctx has ended or the State is closed.
func (s *State[T]) Wait(ctx context.Context, min uint64) (T, uint64, error) {
	panic("TODO: implement Wait")
}

// Close says that there are no more changes. It may be called more than once.
func (s *State[T]) Close() {
	panic("TODO: implement Close")
}
