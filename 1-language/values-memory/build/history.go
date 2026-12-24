// Package history remembers the last values of something: requests, errors, prices.
//
//  1. A Ring holds at most capacity values. Push adds one, and when the ring is full, the
//     oldest value goes.
//  2. All yields the values from the oldest to the newest. The loop may end early. The ring
//     must not be changed during the loop.
//  3. Snapshot returns the values as a slice that belongs to the caller. Changing the slice
//     does not change the ring, and later changes of the ring do not change the slice.
//  4. A value that has left the ring, in whatever way, is not kept alive by it.
//  5. Push and Pop do not allocate.
package history

import "iter"

// Ring holds the last values. It is not safe for concurrent use.
type Ring[T any] struct{}

// New returns an empty ring. The capacity is at least 1.
func New[T any](capacity int) *Ring[T] {
	panic("TODO: implement New")
}

// Push adds a value.
func (r *Ring[T]) Push(v T) {
	panic("TODO: implement Push")
}

// Pop removes the oldest value and returns it, or returns false if there is none.
func (r *Ring[T]) Pop() (T, bool) {
	panic("TODO: implement Pop")
}

// Len returns the number of values.
func (r *Ring[T]) Len() int {
	panic("TODO: implement Len")
}

// Clear removes all values.
func (r *Ring[T]) Clear() {
	panic("TODO: implement Clear")
}

// All returns an iterator over the values.
func (r *Ring[T]) All() iter.Seq[T] {
	panic("TODO: implement All")
}

// Snapshot returns a copy of the values.
func (r *Ring[T]) Snapshot() []T {
	panic("TODO: implement Snapshot")
}
