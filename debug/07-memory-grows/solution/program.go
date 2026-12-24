// Package sessions is the repaired version.
package sessions

import (
	"container/heap"
	"sync"
	"time"
)

// Store holds the sessions. It is safe for concurrent use.
type Store struct {
	ttl time.Duration

	// Every session is in byUser and in queue, exactly once in each.
	mu     sync.Mutex
	byUser map[string]*session
	queue  queue // the next one to end is first
}

type session struct {
	user  string
	ends  time.Time
	index int // in the queue
}

// New returns an empty store.
func New(ttl time.Duration) *Store {
	return &Store{ttl: ttl, byUser: make(map[string]*session)}
}

// Touch creates the session of a user or extends it.
func (s *Store) Touch(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ends := time.Now().Add(s.ttl)
	if old, ok := s.byUser[user]; ok {
		old.ends = ends
		heap.Fix(&s.queue, old.index)
		return
	}
	next := &session{user: user, ends: ends}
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
		delete(s.byUser, old.user)
	}
}

// Active returns the number of sessions that have not ended.
func (s *Store) Active() int {
	s.Purge()
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.byUser)
}

// queue is a heap for container/heap whose elements know their position.
type queue []*session

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].ends.Before(q[j].ends) }
func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}
func (q *queue) Push(x any) {
	s := x.(*session)
	s.index = len(*q)
	*q = append(*q, s)
}
func (q *queue) Pop() any {
	old := *q
	last := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return last
}
