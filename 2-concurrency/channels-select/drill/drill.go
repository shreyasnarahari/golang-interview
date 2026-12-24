// Package drill: three small functions around the select statement.
package drill

import (
	"context"
	"iter"
)

// Merge forwards the values of a and b to the channel that it returns, and closes
// that channel when both a and b are closed. While neither has a value, it uses no
// CPU time. The caller receives until the channel is closed.
func Merge[T any](a, b <-chan T) <-chan T {
	panic("TODO: implement Merge")
}

// Until returns the values of in, until in is closed or ctx ends. The loop over it
// ends promptly in both cases, and no value is received after ctx has ended. The
// iterator needs no goroutine.
func Until[T any](ctx context.Context, in <-chan T) iter.Seq[T] {
	panic("TODO: implement Until")
}

// Next receives one value and waits for it if necessary. Whenever high has a value
// ready, it is taken before one from low. When one channel is closed, Next uses
// only the other. When both are closed, it returns false.
func Next[T any](high, low <-chan T) (T, bool) {
	panic("TODO: implement Next")
}
