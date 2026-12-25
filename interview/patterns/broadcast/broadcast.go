// Package broadcast sends messages to many subscribers.
package broadcast

// Room passes each message on to everybody who is in it. All methods may be called at the same
// time.
//
//  1. Publish never waits for a subscriber.
//  2. A subscriber gets the messages in the order of Publish, without a gap, and beginning
//     with the first one after Subscribe has returned.
//  3. A subscriber who is more than its buffer behind is thrown out: its channel is closed
//     after the messages that are in it already. So everybody who has missed something knows.
//  4. After cancel, or Close, or after being thrown out, a channel is closed exactly once,
//     and the room does not know it any more.
type Room[T any] struct{}

// New returns an empty Room.
func New[T any]() *Room[T] {
	panic("TODO: implement New")
}

// Subscribe adds a subscriber with room for buffer messages, which must be positive. cancel
// may be called more than once, and at any time. After Close, the channel is closed already.
func (r *Room[T]) Subscribe(buffer int) (messages <-chan T, cancel func()) {
	panic("TODO: implement Subscribe")
}

// Publish sends m to all subscribers. After Close, it does nothing.
func (r *Room[T]) Publish(m T) {
	panic("TODO: implement Publish")
}

// Len returns the number of subscribers.
func (r *Room[T]) Len() int {
	panic("TODO: implement Len")
}

// Close closes all channels.
func (r *Room[T]) Close() {
	panic("TODO: implement Close")
}
