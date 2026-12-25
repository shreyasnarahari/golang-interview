// Package lru is a cache with a fixed size.
package lru

import "time"

// Cache holds up to a fixed number of entries. All methods may be called at the same time,
// and take the same time, however many entries there are.
type Cache[K comparable, V any] struct{}

// New returns a Cache for up to size entries, which must be positive. An entry expires ttl
// after it was written. If ttl is 0, entries never expire.
func New[K comparable, V any](size int, ttl time.Duration) *Cache[K, V] {
	panic("TODO: implement New")
}

// Get returns the value for k. An entry that has expired is not there any more. Reading an
// entry counts as a use, and does not make it live longer.
func (c *Cache[K, V]) Get(k K) (V, bool) {
	panic("TODO: implement Get")
}

// Put stores v for k. That counts as a use, and the time begins again. If there is no room,
// the entry whose last use is the oldest has to go.
func (c *Cache[K, V]) Put(k K, v V) {
	panic("TODO: implement Put")
}

// Len returns the number of entries that are in memory, also if they have expired.
func (c *Cache[K, V]) Len() int {
	panic("TODO: implement Len")
}
