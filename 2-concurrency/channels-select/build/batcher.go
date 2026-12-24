// Package batcher collects single items into batches, as for a database or a
// remote service that charges for each call.
//
//  1. Every item for which Add returned true is delivered exactly once. Items from
//     one goroutine keep their order.
//  2. A batch has at least one item and at most the maximum size.
//  3. A full batch is delivered at once. Any other batch is delivered when its
//     first item has waited for the maximum delay, not earlier and not later. If
//     the consumer is slow, Add blocks until it is ready.
//  4. Close delivers what is left and returns when the consumer has finished with
//     it. After that, Add returns false. Close may be called more than once.
//  5. A batch belongs to the consumer from the moment it is delivered. The Batcher
//     never touches it again.
package batcher

import "time"

// Batcher collects items of type T. It is safe for concurrent use.
type Batcher[T any] struct{}

// New returns a Batcher that calls consume with each batch. Calls of consume never
// overlap. The caller must call Close.
func New[T any](maxSize int, maxDelay time.Duration, consume func(batch []T)) *Batcher[T] {
	panic("TODO: implement New")
}

// Add hands over one item. It returns false, and the item is not delivered, if the
// Batcher is closed.
func (b *Batcher[T]) Add(item T) bool {
	panic("TODO: implement Add")
}

// Close delivers what is left and stops the Batcher.
func (b *Batcher[T]) Close() {
	panic("TODO: implement Close")
}
