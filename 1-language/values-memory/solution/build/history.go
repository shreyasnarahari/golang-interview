// Package history is the reference solution.
package history

import "iter"

// Ring holds the last values.
type Ring[T any] struct {
	slots []T
	first int // index of the oldest value
	n     int // number of values; the other slots hold the zero value
}

// New returns an empty ring.
func New[T any](capacity int) *Ring[T] {
	return &Ring[T]{slots: make([]T, max(capacity, 1))}
}

// at returns the slot of the i-th value, counted from the oldest.
func (r *Ring[T]) at(i int) *T { return &r.slots[(r.first+i)%len(r.slots)] }

// Push adds a value. In a full ring, its slot is the one of the oldest value.
func (r *Ring[T]) Push(v T) {
	*r.at(r.n) = v
	if r.n == len(r.slots) {
		r.first = (r.first + 1) % len(r.slots)
	} else {
		r.n++
	}
}

// Pop removes the oldest value.
func (r *Ring[T]) Pop() (T, bool) {
	var zero T
	if r.n == 0 {
		return zero, false
	}
	slot := r.at(0)
	v := *slot
	*slot = zero // the ring must not keep it alive
	r.first = (r.first + 1) % len(r.slots)
	r.n--
	return v, true
}

// Len returns the number of values.
func (r *Ring[T]) Len() int { return r.n }

// Clear removes all values.
func (r *Ring[T]) Clear() {
	clear(r.slots) // sets every element to its zero value
	r.first, r.n = 0, 0
}

// All returns an iterator over the values.
func (r *Ring[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range r.n {
			if !yield(*r.at(i)) {
				return
			}
		}
	}
}

// Snapshot returns a copy of the values.
func (r *Ring[T]) Snapshot() []T {
	out := make([]T, 0, r.n)
	for v := range r.All() {
		out = append(out, v)
	}
	return out
}
