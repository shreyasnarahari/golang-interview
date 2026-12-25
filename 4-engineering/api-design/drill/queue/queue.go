// Package queue is the third drill. The code works, and everything in it is exported. Before
// it is published, decide what clients need, and hide the rest: what they can reach, you can
// never change again.
//
// Clients need a queue for several goroutines, with Push, Pop and Len, whose zero value is
// ready to use. For monitoring, they want to look at all elements, the oldest first,
// without removing them: that is Snapshot. What they do with the result must not matter to
// the queue.
package queue

import "sync"

// Queue is a queue in a ring.
type Queue[T any] struct {
	sync.Mutex
	Ring  []T
	Head  int
	Count int
}

// Push adds an element.
func (q *Queue[T]) Push(v T) {
	q.Lock()
	defer q.Unlock()
	if q.Count == len(q.Ring) {
		q.Grow()
	}
	q.Ring[(q.Head+q.Count)%len(q.Ring)] = v
	q.Count++
}

// Pop removes the oldest element. It returns false if there is none.
func (q *Queue[T]) Pop() (T, bool) {
	q.Lock()
	defer q.Unlock()
	var zero T
	if q.Count == 0 {
		return zero, false
	}
	v := q.Ring[q.Head]
	q.Ring[q.Head] = zero
	q.Head = (q.Head + 1) % len(q.Ring)
	q.Count--
	return v, true
}

// Grow makes the ring larger. The caller must hold the lock.
func (q *Queue[T]) Grow() {
	ring := make([]T, max(4, 2*len(q.Ring)))
	n := copy(ring, q.Ring[q.Head:])
	copy(ring[n:], q.Ring[:q.Head])
	q.Ring, q.Head = ring, 0
}

// Len returns the number of elements.
func (q *Queue[T]) Len() int {
	q.Lock()
	defer q.Unlock()
	return q.Count
}

// Snapshot returns all elements, the oldest first.
func (q *Queue[T]) Snapshot() []T {
	if q.Head+q.Count <= len(q.Ring) {
		return q.Ring[q.Head : q.Head+q.Count]
	}
	q.Grow()
	return q.Ring[:q.Count]
}
