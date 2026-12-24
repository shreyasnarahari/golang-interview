// Package batcher is the reference solution. One goroutine owns the batch, so there
// is nothing to lock.
package batcher

import (
	"sync"
	"time"
)

// Batcher collects items of type T.
type Batcher[T any] struct {
	items     chan T // unbuffered: a completed send means that run has the item
	closing   chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// New returns a Batcher that calls consume with each batch.
func New[T any](maxSize int, maxDelay time.Duration, consume func(batch []T)) *Batcher[T] {
	b := &Batcher[T]{
		items:   make(chan T),
		closing: make(chan struct{}),
		done:    make(chan struct{}),
	}
	go b.run(maxSize, maxDelay, consume)
	return b
}

func (b *Batcher[T]) run(maxSize int, maxDelay time.Duration, consume func([]T)) {
	defer close(b.done)
	var batch []T
	timer := time.NewTimer(maxDelay)
	defer timer.Stop()
	timer.Stop() // it runs only while there is a batch
	for {
		select {
		case item := <-b.items:
			batch = append(batch, item)
			if len(batch) == 1 {
				timer.Reset(maxDelay)
			}
			if len(batch) < maxSize {
				continue
			}
		case <-timer.C:
		case <-b.closing:
			if len(batch) > 0 {
				consume(batch)
			}
			return
		}
		timer.Stop()
		consume(batch)
		batch = nil // a new array: the old one is the consumer's
	}
}

// Add hands over one item.
func (b *Batcher[T]) Add(item T) bool {
	select {
	case b.items <- item:
		return true
	case <-b.closing:
		return false
	}
}

// Close delivers what is left and stops the Batcher.
func (b *Batcher[T]) Close() {
	b.closeOnce.Do(func() { close(b.closing) })
	<-b.done
}
