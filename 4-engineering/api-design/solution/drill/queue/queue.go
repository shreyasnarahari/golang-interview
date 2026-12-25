// Package queue is the reference solution of the third drill.
//
// The embedded mutex was the worst part: with it, Lock and Unlock are methods of Queue. Any
// client could have held the lock, and removing it later would break those that do. The
// second worst was Snapshot, which gave away the ring itself, and without the lock.
package queue

import "sync"

// Queue is a queue in a ring.
type Queue[T any] struct {
	mu    sync.Mutex
	ring  []T
	head  int
	count int
}

// Push adds an element.
func (q *Queue[T]) Push(v T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.count == len(q.ring) {
		q.grow()
	}
	q.ring[(q.head+q.count)%len(q.ring)] = v
	q.count++
}

// Pop removes the oldest element. It returns false if there is none.
func (q *Queue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var zero T
	if q.count == 0 {
		return zero, false
	}
	v := q.ring[q.head]
	q.ring[q.head] = zero
	q.head = (q.head + 1) % len(q.ring)
	q.count--
	return v, true
}

// grow makes the ring larger. The caller must hold the lock.
func (q *Queue[T]) grow() {
	ring := make([]T, max(4, 2*len(q.ring)))
	n := copy(ring, q.ring[q.head:])
	copy(ring[n:], q.ring[:q.head])
	q.ring, q.head = ring, 0
}

// Len returns the number of elements.
func (q *Queue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.count
}

// Snapshot returns a copy of all elements, the oldest first.
func (q *Queue[T]) Snapshot() []T {
	q.mu.Lock()
	defer q.mu.Unlock()
	all := make([]T, 0, q.count)
	for i := range q.count {
		all = append(all, q.ring[(q.head+i)%len(q.ring)])
	}
	return all
}
