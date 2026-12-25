// Package broadcast is the answer.
package broadcast

import "sync"

// Room passes each message on to everybody who is in it.
type Room[T any] struct {
	// mu makes the order of the messages the same for everybody. It is held during a send,
	// which is allowed only because no send here ever waits. And whoever closes a channel
	// holds it too, so nobody sends on a closed one.
	mu          sync.Mutex
	subscribers map[chan T]struct{}
	closed      bool
}

// New returns an empty Room.
func New[T any]() *Room[T] {
	return &Room[T]{subscribers: make(map[chan T]struct{})}
}

// Subscribe adds a subscriber.
func (r *Room[T]) Subscribe(buffer int) (messages <-chan T, cancel func()) {
	ch := make(chan T, buffer)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		close(ch)
		return ch, func() {}
	}
	r.subscribers[ch] = struct{}{}
	return ch, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.removeLocked(ch)
	}
}

// removeLocked closes a channel, unless somebody has done so already.
func (r *Room[T]) removeLocked(ch chan T) {
	if _, ok := r.subscribers[ch]; ok {
		delete(r.subscribers, ch)
		close(ch)
	}
}

// Publish sends m to all subscribers.
func (r *Room[T]) Publish(m T) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for ch := range r.subscribers {
		select {
		case ch <- m:
		default:
			r.removeLocked(ch) // to delete during a loop over a map is allowed
		}
	}
}

// Len returns the number of subscribers.
func (r *Room[T]) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.subscribers)
}

// Close closes all channels.
func (r *Room[T]) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	for ch := range r.subscribers {
		r.removeLocked(ch)
	}
}
