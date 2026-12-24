// Package ttlcache is finished and correct. Your job is to write its tests, in
// cache_test.go. They are graded against hidden versions of this file that each
// break one of the numbered promises.
package ttlcache

import (
	"container/list"
	"slices"
	"sync"
	"time"
)

// Cache is a bounded key-value cache whose entries expire. It is safe for
// concurrent use.
//
//  1. An entry can be read until it is ttl old. At exactly ttl it is gone.
//  2. Ages are measured with the full resolution of the clock.
//  3. Get finds every live entry, whatever its value. Empty and nil values count.
//  4. The caller owns the slice that Get returns. Changing it does not change
//     the cache.
//  5. Set with a version lower than that of the live entry has no effect and
//     returns false. Any other Set replaces the value and restarts its ttl.
//  6. Update is atomic: concurrent updates of one key are applied one after the
//     other, and none is lost.
//  7. There are never more than capacity entries. When a new key needs room, the
//     least recently used one goes. Get, Set and Update count as use.
//  8. Every method may be called from several goroutines at once.
//  9. A background sweeper removes expired entries. Close stops it.
//  10. onEvict is called once for each entry that expires or is pushed out. When
//     Close returns, onEvict is not running and is not called again.
type Cache struct {
	capacity int
	ttl      time.Duration
	onEvict  func(key string)

	mu      sync.Mutex
	entries map[string]*list.Element
	order   *list.List // of *entry; the most recently used is at the front

	stop, done chan struct{}
	closeOnce  sync.Once
}

type entry struct {
	key     string
	value   []byte
	version int
	expires time.Time
}

// New returns a cache and starts its sweeper, which runs every sweep. onEvict
// may be nil. The caller must call Close.
func New(capacity int, ttl, sweep time.Duration, onEvict func(key string)) *Cache {
	if onEvict == nil {
		onEvict = func(string) {}
	}
	c := &Cache{
		capacity: capacity,
		ttl:      ttl,
		onEvict:  onEvict,
		entries:  make(map[string]*list.Element),
		order:    list.New(),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
	go c.sweepEvery(sweep)
	return c
}

// Get returns a copy of the value and whether there is a live entry.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.live(key)
	if e == nil {
		return nil, false
	}
	return slices.Clone(e.value), true
}

// Set stores a copy of value, unless a newer version is there already.
func (c *Cache) Set(key string, value []byte, version int) bool {
	c.mu.Lock()
	if e := c.live(key); e != nil && version < e.version {
		c.mu.Unlock()
		return false
	}
	evicted := c.store(key, slices.Clone(value), version)
	c.mu.Unlock()
	c.report(evicted)
	return true
}

// Update replaces the value of key by f(old), and adds 1 to the version. For a
// missing key, old is nil and the version starts at 1. f must not call the cache.
func (c *Cache) Update(key string, f func(old []byte) []byte) {
	c.mu.Lock()
	var old []byte
	version := 0
	if e := c.live(key); e != nil {
		old, version = e.value, e.version
	}
	evicted := c.store(key, f(slices.Clone(old)), version+1)
	c.mu.Unlock()
	c.report(evicted)
}

// Len returns the number of live entries.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	now := time.Now()
	for _, el := range c.entries {
		if now.Before(el.Value.(*entry).expires) {
			n++
		}
	}
	return n
}

// Close stops the sweeper and waits for it. It may be called more than once.
func (c *Cache) Close() {
	c.closeOnce.Do(func() { close(c.stop) })
	<-c.done
}

// live returns the entry for key and marks it as used, or nil. The caller holds
// the lock.
func (c *Cache) live(key string) *entry {
	el, ok := c.entries[key]
	if !ok {
		return nil
	}
	e := el.Value.(*entry)
	if !time.Now().Before(e.expires) {
		return nil // the sweeper will remove it
	}
	c.order.MoveToFront(el)
	return e
}

// store writes an entry and returns the keys that had to make room. The caller
// holds the lock.
func (c *Cache) store(key string, value []byte, version int) (evicted []string) {
	e := &entry{key, value, version, time.Now().Add(c.ttl)}
	if el, ok := c.entries[key]; ok {
		el.Value = e
		c.order.MoveToFront(el)
		return nil
	}
	c.entries[key] = c.order.PushFront(e)
	for len(c.entries) > c.capacity {
		evicted = append(evicted, c.remove(c.order.Back()))
	}
	return evicted
}

func (c *Cache) remove(el *list.Element) (key string) {
	key = el.Value.(*entry).key
	c.order.Remove(el)
	delete(c.entries, key)
	return key
}

func (c *Cache) report(keys []string) {
	for _, key := range keys {
		c.onEvict(key)
	}
}

func (c *Cache) sweepEvery(interval time.Duration) {
	defer close(c.done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stop:
			return
		case <-ticker.C:
			c.report(c.expired())
		}
	}
}

// expired removes the entries that are too old and returns their keys.
func (c *Cache) expired() (keys []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for _, el := range c.entries {
		if !now.Before(el.Value.(*entry).expires) {
			keys = append(keys, c.remove(el))
		}
	}
	return keys
}
