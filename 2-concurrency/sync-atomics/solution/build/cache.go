// Package cache is the reference solution.
package cache

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"sync"
)

// Cache maps keys to values that take time to load.
//
// The lock protects one invariant: a key is in entries, or in calls, or in
// neither, and never in both. It is held for a few operations on maps, and never
// during a load.
type Cache[K comparable, V any] struct {
	capacity int

	mu      sync.Mutex
	entries map[K]*list.Element
	order   *list.List // of *entry[K, V]; the most recently used is at the front
	calls   map[K]*call[V]
}

type entry[K comparable, V any] struct {
	key K
	val V
}

// call is a load in flight. val and err are written before done is closed, and
// read after it.
type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// PanicError reports that a load panicked.
type PanicError struct {
	Value any
}

func (e *PanicError) Error() string { return fmt.Sprintf("cache: load panicked: %v", e.Value) }

// errExited stays the result if load neither returns nor panics (runtime.Goexit).
var errExited = errors.New("cache: load ended its goroutine")

// New returns an empty cache.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{
		capacity: max(capacity, 1),
		entries:  make(map[K]*list.Element),
		order:    list.New(),
		calls:    make(map[K]*call[V]),
	}
}

// GetOrLoad returns the value for key and loads it if necessary.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	c.mu.Lock()
	if el, ok := c.entries[key]; ok {
		c.order.MoveToFront(el)
		c.mu.Unlock()
		return el.Value.(*entry[K, V]).val, nil // an entry is never changed
	}
	cl, ok := c.calls[key]
	if !ok {
		cl = &call[V]{done: make(chan struct{}), err: errExited}
		c.calls[key] = cl
		go c.run(context.WithoutCancel(ctx), key, cl, load)
	}
	c.mu.Unlock()

	select {
	case <-cl.done:
		return cl.val, cl.err
	case <-ctx.Done():
		var zero V
		return zero, context.Cause(ctx)
	}
}

func (c *Cache[K, V]) run(ctx context.Context, key K, cl *call[V], load func(context.Context) (V, error)) {
	defer func() {
		if v := recover(); v != nil {
			cl.err = &PanicError{Value: v}
		}
		// The value goes in as the call goes out, under one lock. Otherwise there
		// is a moment at which a caller finds neither and loads again.
		c.mu.Lock()
		delete(c.calls, key)
		if cl.err == nil {
			c.store(key, cl.val)
		}
		c.mu.Unlock()
		close(cl.done)
	}()
	cl.val, cl.err = load(ctx)
}

// store adds an entry and makes room for it. The caller holds the lock.
func (c *Cache[K, V]) store(key K, val V) {
	for len(c.entries) >= c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.entries, oldest.Value.(*entry[K, V]).key)
	}
	c.entries[key] = c.order.PushFront(&entry[K, V]{key, val})
}

// Len returns the number of entries.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
