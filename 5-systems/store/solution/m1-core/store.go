// Package core is the reference solution of milestone 1.
//
// All data is in an immutable tree (see tree.go), and root points to the current one.
// A reader loads the pointer once and then has a snapshot for as long as it likes. A
// writer builds a new tree that shares almost everything with the old one, and swaps the
// pointer. Writers take turns with a mutex. That swap is the one moment at which an
// operation happens.
package core

import (
	"container/heap"
	"iter"
	"sync"
	"sync/atomic"
	"time"
)

// Item is what the store holds for a key.
type Item struct {
	Value   string
	Expires time.Time // the first moment at which the key is gone; zero means never
}

func (it Item) live(now time.Time) bool {
	return it.Expires.IsZero() || now.Before(it.Expires)
}

// Store is an ordered map in memory. All methods may be called at the same time.
type Store struct {
	root atomic.Pointer[node] // stored only with mu held

	mu        sync.Mutex
	deadlines deadlines
	timer     *time.Timer // calls expire; nil until the first deadline
	due       time.Time   // when the timer fires; zero if it is not running
	closed    bool
}

// New returns an empty Store.
func New() *Store { return new(Store) }

// Get returns the item of key, and whether there is one.
func (s *Store) Get(key string) (Item, bool) {
	it, ok := s.root.Load().get(key)
	if !ok || !it.live(time.Now()) {
		return Item{}, false
	}
	return it, true
}

// Set stores it under key. It replaces the value and the time at which the key expires.
// If that time has come already, the key is gone afterwards.
func (s *Store) Set(key string, it Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setLocked(key, it)
}

func (s *Store) setLocked(key string, it Item) {
	root := s.root.Load()
	before, _ := root.get(key)
	s.root.Store(root.set(key, it))
	// The index has an entry for the old deadline already.
	if !it.Expires.IsZero() && !it.Expires.Equal(before.Expires) {
		heap.Push(&s.deadlines, deadline{it.Expires, key})
	}
	s.compactLocked()
	s.scheduleLocked()
}

// Delete removes key and reports whether it was there.
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	root := s.root.Load()
	it, ok := root.get(key)
	if !ok {
		return false
	}
	s.root.Store(root.delete(key))
	s.compactLocked()
	return it.live(time.Now())
}

// CompareAndSwap replaces the value of key by new if it is old, and reports whether it
// did. It does not create keys, and it does not change when the key expires.
func (s *Store) CompareAndSwap(key, old, new string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.Get(key)
	if !ok || it.Value != old {
		return false
	}
	s.setLocked(key, Item{Value: new, Expires: it.Expires})
	return true
}

// Range returns the items with from <= key < to in the order of their keys, compared
// byte by byte. An empty to means that there is no upper end. The items are those that
// were live when Range was called, also if the loop starts later or runs twice. The body
// of the loop may use the store.
func (s *Store) Range(from, to string) iter.Seq2[string, Item] {
	root, now := s.root.Load(), time.Now()
	return func(yield func(string, Item) bool) {
		root.walk(from, to, func(key string, it Item) bool {
			return !it.live(now) || yield(key, it)
		})
	}
}

// Len returns the number of live keys.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.purgeLocked(time.Now()) {
	}
	return s.root.Load().len()
}

// Close stops everything that runs in the background. The store must not be used
// afterwards, except that Close may be called again.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.timer != nil {
		s.timer.Stop()
	}
}

// deadline says that key may expire at a certain time. It is only a hint: the key may
// have been written again since. What counts is the item in the tree.
type deadline struct {
	at  time.Time
	key string
}

// deadlines is a heap with the earliest deadline first.
type deadlines []deadline

func (d deadlines) Len() int           { return len(d) }
func (d deadlines) Less(i, j int) bool { return d[i].at.Before(d[j].at) }
func (d deadlines) Swap(i, j int)      { d[i], d[j] = d[j], d[i] }
func (d *deadlines) Push(x any)        { *d = append(*d, x.(deadline)) }
func (d *deadlines) Pop() any {
	last := len(*d) - 1
	x := (*d)[last]
	(*d)[last] = deadline{} // lets go of the key
	*d = (*d)[:last]
	return x
}

const (
	// purgeBatch bounds how long writers wait for the removal of expired keys.
	purgeBatch = 1000
	// purgeDelay lets deadlines that are close together share one timer.
	purgeDelay = 100 * time.Millisecond
)

// purgeLocked removes a batch of expired keys, and reports whether there are more.
func (s *Store) purgeLocked(now time.Time) bool {
	root := s.root.Load()
	for range purgeBatch {
		if len(s.deadlines) == 0 || now.Before(s.deadlines[0].at) {
			s.root.Store(root)
			return false
		}
		key := heap.Pop(&s.deadlines).(deadline).key
		if it, ok := root.get(key); ok && !it.live(now) {
			root = root.delete(key)
		}
	}
	s.root.Store(root)
	return true
}

// compactLocked rebuilds the index when most of its entries are out of date. Otherwise a
// key that is written again and again would leave an entry behind every time. The work is
// proportional to the size of the tree, and at least as many writes lie in between.
func (s *Store) compactLocked() {
	root := s.root.Load()
	if len(s.deadlines) <= 2*root.len()+64 {
		return
	}
	s.deadlines = nil // the old array may be far too large
	for key, it := range root.all() {
		if !it.Expires.IsZero() {
			s.deadlines = append(s.deadlines, deadline{it.Expires, key})
		}
	}
	heap.Init(&s.deadlines)
}

// scheduleLocked makes sure that the timer fires soon after the earliest deadline.
func (s *Store) scheduleLocked() {
	if s.closed || len(s.deadlines) == 0 {
		return
	}
	due := s.deadlines[0].at.Add(purgeDelay)
	if !s.due.IsZero() && !due.Before(s.due) {
		return
	}
	s.due = due
	if s.timer == nil {
		s.timer = time.AfterFunc(time.Until(due), s.expire)
	} else {
		s.timer.Reset(time.Until(due))
	}
}

// expire runs when the timer fires.
func (s *Store) expire() {
	s.mu.Lock()
	defer s.mu.Unlock()
	more := s.purgeLocked(time.Now())
	s.due = time.Time{}
	if more && !s.closed {
		s.due = time.Now()
		s.timer.Reset(0) // lets waiting writers in between
		return
	}
	s.scheduleLocked()
}
