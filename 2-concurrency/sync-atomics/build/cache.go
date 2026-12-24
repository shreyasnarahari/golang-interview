// Package cache is a bounded cache that loads missing values, and loads each one
// only once, however many callers ask for it.
//
//  1. At most one load for a key is in flight. Everybody who asks for the key
//     meanwhile gets that load's result.
//  2. A caller whose context ends returns promptly, with the cause. The load goes on
//     for the others, and its context does not end.
//  3. An error is returned to those who waited for it, and is not kept. The next
//     call loads again.
//  4. If load panics, everybody who waits gets a *PanicError. The cache stays usable.
//  5. There are never more than capacity entries. When a new one needs room, the
//     least recently used one goes.
//  6. Loads for different keys do not wait for each other.
package cache

import (
	"context"
	"fmt"
)

// Cache maps keys to values that take time to load. It is safe for concurrent use.
type Cache[K comparable, V any] struct{}

// PanicError reports that a load panicked.
type PanicError struct {
	Value any // what was passed to panic
}

func (e *PanicError) Error() string { return fmt.Sprintf("cache: load panicked: %v", e.Value) }

// New returns an empty cache. The capacity is at least 1.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	panic("TODO: implement New")
}

// GetOrLoad returns the value for key. If it is missing, it calls load and keeps
// the result. load runs on a goroutine of its own. Its context has the values of
// ctx, and does not end with it.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	panic("TODO: implement GetOrLoad")
}

// Len returns the number of entries.
func (c *Cache[K, V]) Len() int {
	panic("TODO: implement Len")
}
