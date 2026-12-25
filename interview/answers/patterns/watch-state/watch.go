// Package watch is the answer.
package watch

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed says that there will be no more changes.
var ErrClosed = errors.New("watch: closed")

// State is a value with a version.
type State[T any] struct {
	mu      sync.Mutex
	value   T
	version uint64
	closed  bool
	changed chan struct{} // closed at the next change, and then replaced by another one
}

// New returns a State with its first value.
func New[T any](v T) *State[T] {
	return &State[T]{value: v, version: 1, changed: make(chan struct{})}
}

// Get returns the value and its version.
func (s *State[T]) Get() (T, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, s.version
}

// Set replaces the value, and returns the new version.
func (s *State[T]) Set(v T) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.version, ErrClosed
	}
	s.value = v
	s.version++
	close(s.changed) // wakes everybody at once
	s.changed = make(chan struct{})
	return s.version, nil
}

// Wait returns the current value and its version as soon as the version is at least min.
func (s *State[T]) Wait(ctx context.Context, min uint64) (T, uint64, error) {
	var zero T
	for {
		s.mu.Lock()
		// The state and the channel for the next change are read in one step. Otherwise, a
		// change in between would go unnoticed.
		value, version, closed, changed := s.value, s.version, s.closed, s.changed
		s.mu.Unlock()
		if version >= min {
			return value, version, nil
		}
		if closed {
			return zero, version, ErrClosed
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return zero, version, ctx.Err()
		}
	}
}

// Close says that there are no more changes.
func (s *State[T]) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.changed)
	}
}
