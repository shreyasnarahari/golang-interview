// Package drill holds the reference solutions.
package drill

import (
	"maps"
	"sync"
	"sync/atomic"
)

// Lazy is a value that is loaded when it is first needed. sync.Once and
// sync.OnceValue do not fit, because they never try again.
type Lazy[T any] struct {
	load func() (T, error)

	mu     sync.Mutex
	loaded bool
	val    T
}

// NewLazy returns a Lazy that loads its value with load.
func NewLazy[T any](load func() (T, error)) *Lazy[T] {
	return &Lazy[T]{load: load}
}

// Get returns the value and loads it if necessary. A failed load is followed by
// the next waiting caller's attempt, one after the other.
func (l *Lazy[T]) Get() (T, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.loaded {
		return l.val, nil
	}
	val, err := l.load()
	if err != nil {
		var zero T
		return zero, err
	}
	l.val, l.loaded = val, true
	return val, nil
}

// Limits is a configuration that is read all the time and changed rarely.
type Limits struct {
	current atomic.Pointer[map[string]int]
}

// Snapshot returns the current limits.
func (l *Limits) Snapshot() map[string]int {
	if p := l.current.Load(); p != nil {
		return *p
	}
	return nil
}

// Update changes the limits.
func (l *Limits) Update(f func(limits map[string]int)) {
	for {
		old := l.current.Load()
		next := make(map[string]int)
		if old != nil {
			next = maps.Clone(*old)
		}
		f(next)
		// If somebody else was faster, start again from their version.
		if l.current.CompareAndSwap(old, &next) {
			return
		}
	}
}
