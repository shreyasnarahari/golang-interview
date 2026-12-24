// Package drill holds the reference solutions.
package drill

import (
	"context"
	"iter"
)

// Merge forwards the values of a and b until both are closed.
func Merge[T any](a, b <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			var v T
			var ok bool
			// A closed channel is always ready. A nil channel never is, so
			// setting it to nil takes its case out of the select.
			select {
			case v, ok = <-a:
				if !ok {
					a = nil
					continue
				}
			case v, ok = <-b:
				if !ok {
					b = nil
					continue
				}
			}
			out <- v
		}
	}()
	return out
}

// Until returns the values of in, until in is closed or ctx ends.
func Until[T any](ctx context.Context, in <-chan T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			// If both are ready, select picks at random, so look at ctx first.
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok || !yield(v) {
					return
				}
			}
		}
	}
}

// Next receives one value and prefers high.
func Next[T any](high, low <-chan T) (T, bool) {
	select {
	case v, ok := <-high:
		if ok {
			return v, true
		}
		v, ok = <-low
		return v, ok
	default:
	}
	// high has nothing now, so wait for whichever is first.
	select {
	case v, ok := <-high:
		if ok {
			return v, true
		}
		v, ok = <-low
		return v, ok
	case v, ok := <-low:
		if ok {
			return v, true
		}
		v, ok = <-high
		return v, ok
	}
}
