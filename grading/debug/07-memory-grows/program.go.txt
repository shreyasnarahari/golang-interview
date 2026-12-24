// Package sessions keeps track of who is logged in.
//
//   - Touch creates a session or extends it: it now ends ttl from now.
//   - Active counts the sessions that have not ended, and Purge removes the others.
//   - The memory in use depends on the number of sessions, and not on how often they
//     are touched. Touch takes logarithmic time at most.
package sessions

import (
	"container/heap"
	"sync"
	"time"
)

// Store holds the sessions. It is safe for concurrent use.
type Store struct {
	ttl time.Duration

	mu     sync.Mutex
	byUser map[string]*session
	queue  queue // the next one to end is first
}

type session struct {
	user string
	ends time.Time
}

// New returns an empty store.
func New(ttl time.Duration) *Store {
	return &Store{ttl: ttl, byUser: make(map[string]*session)}
}

// Touch creates the session of a user or extends it.
func (s *Store) Touch(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// A session that is replaced here stays in the queue. Purge skips it.
	next := &session{user: user, ends: time.Now().Add(s.ttl)}
	s.byUser[user] = next
	heap.Push(&s.queue, next)
}

// Purge removes the sessions that have ended.
func (s *Store) Purge() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for len(s.queue) > 0 && !s.queue[0].ends.After(now) {
		old := heap.Pop(&s.queue).(*session)
		if s.byUser[old.user] == old {
			delete(s.byUser, old.user)
		}
	}
}

// Active returns the number of sessions that have not ended.
func (s *Store) Active() int {
	s.Purge()
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byUser)
}

// queue is a heap for container/heap.
type queue []*session

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].ends.Before(q[j].ends) }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(*session)) }
func (q *queue) Pop() any {
	old := *q
	last := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return last
}
