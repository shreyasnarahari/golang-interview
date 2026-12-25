// Package lru is the answer.
package lru

import (
	"sync"
	"time"
)

// Cache holds up to a fixed number of entries.
type Cache[K comparable, V any] struct {
	size int
	ttl  time.Duration

	mu      sync.Mutex // and no RWMutex: Get changes the order
	entries map[K]*entry[K, V]
	// root is in a ring with all entries. root.next was used last, and root.prev is the next
	// one to go. An empty ring is root alone, so there are no special cases.
	root entry[K, V]
}

type entry[K comparable, V any] struct {
	key        K // needed to remove the entry from the map
	value      V
	expires    time.Time
	prev, next *entry[K, V]
}

// New returns a Cache for up to size entries.
func New[K comparable, V any](size int, ttl time.Duration) *Cache[K, V] {
	c := &Cache[K, V]{size: size, ttl: ttl, entries: make(map[K]*entry[K, V])}
	c.root.prev, c.root.next = &c.root, &c.root
	return c
}

func (e *entry[K, V]) unlink() {
	e.prev.next, e.next.prev = e.next, e.prev
}

func (c *Cache[K, V]) pushFront(e *entry[K, V]) {
	e.prev, e.next = &c.root, c.root.next
	e.prev.next, e.next.prev = e, e
}

func (c *Cache[K, V]) remove(e *entry[K, V]) {
	e.unlink()
	delete(c.entries, e.key)
}

// Get returns the value for k.
func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var zero V
	e, ok := c.entries[k]
	if !ok {
		return zero, false
	}
	if c.ttl > 0 && !time.Now().Before(e.expires) {
		c.remove(e)
		return zero, false
	}
	e.unlink()
	c.pushFront(e)
	return e.value, true
}

// Put stores v for k.
func (c *Cache[K, V]) Put(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.entries[k]; ok {
		c.remove(old)
	} else if len(c.entries) >= c.size {
		c.remove(c.root.prev)
	}
	e := &entry[K, V]{key: k, value: v, expires: time.Now().Add(c.ttl)}
	c.entries[k] = e
	c.pushFront(e)
}

// Len returns the number of entries.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
