// Package ring is a queue between exactly two goroutines: one that pushes and one
// that pops. It uses atomic operations and no locks.
//
//  1. Pop returns the values in the order in which they were pushed, each one
//     exactly once.
//  2. The ring holds exactly capacity values. Push returns false only if it is
//     full, and Pop returns false only if it is empty.
//  3. What the producer wrote before a Push is visible to the consumer after the Pop
//     that returns the value.
//  4. The ring keeps no reference to a value that has been popped.
//
// Write a comment on each atomic operation. It names the edge that the operation
// provides: which access on the other side is ordered before or after it.
package ring

// Ring is a queue for one producer and one consumer. Push may be called from one
// goroutine at a time, and Pop from one goroutine at a time.
type Ring[T any] struct{}

// New returns an empty ring. The capacity is at least 1, and any number is allowed.
func New[T any](capacity int) *Ring[T] {
	panic("TODO: implement New")
}

// Push adds a value, or returns false if there is no room. It never waits.
func (r *Ring[T]) Push(v T) bool {
	panic("TODO: implement Push")
}

// Pop removes the oldest value, or returns false if there is none. It never waits.
func (r *Ring[T]) Pop() (T, bool) {
	panic("TODO: implement Pop")
}
