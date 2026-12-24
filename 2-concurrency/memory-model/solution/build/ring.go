// Package ring is the reference solution.
package ring

import "sync/atomic"

// Ring is a queue for one producer and one consumer.
//
// head and tail only grow. The slots from head up to tail are filled and belong to
// the consumer, the others are empty and belong to the producer. Each index is
// written by one side only, and moving it hands a slot over to the other side.
type Ring[T any] struct {
	slots []T
	head  atomic.Uint64 // the number of values popped; written by the consumer
	_     [56]byte      // keeps the two indexes on different cache lines
	tail  atomic.Uint64 // the number of values pushed; written by the producer
}

// New returns an empty ring.
func New[T any](capacity int) *Ring[T] {
	return &Ring[T]{slots: make([]T, max(capacity, 1))}
}

// Push adds a value, or returns false if there is no room.
func (r *Ring[T]) Push(v T) bool {
	tail := r.tail.Load() // no edge needed: only this goroutine writes tail
	// Observes the Store in Pop. So the consumer has finished with every slot below
	// head+capacity before we write to it.
	if tail-r.head.Load() == uint64(len(r.slots)) {
		return false
	}
	r.slots[tail%uint64(len(r.slots))] = v
	// Publishes the slot: the write above is ordered before every Pop whose Load
	// observes this value.
	r.tail.Store(tail + 1)
	return true
}

// Pop removes the oldest value, or returns false if there is none.
func (r *Ring[T]) Pop() (T, bool) {
	var zero T
	head := r.head.Load() // no edge needed: only this goroutine writes head
	// Observes the Store in Push. So the slot was written before we read it, and with
	// it everything that the producer wrote earlier.
	if head == r.tail.Load() {
		return zero, false
	}
	slot := &r.slots[head%uint64(len(r.slots))]
	v := *slot
	*slot = zero
	// Gives the slot back: the read and the clearing are ordered before every Push
	// whose Load observes this value.
	r.head.Store(head + 1)
	return v, true
}
