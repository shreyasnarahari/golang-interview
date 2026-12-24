// Package drill: three small functions in which it matters whose context it is.
package drill

import (
	"context"
	"errors"
	"net"
	"time"
)

// ErrTimeout is returned by Query when Query's own time limit was the reason.
var ErrTimeout = errors.New("drill: the query took too long")

// Query runs f and gives it at most timeout.
//
// If f fails because this limit was reached, the error matches ErrTimeout. If it
// fails because ctx ended, whether by cancellation or by a deadline of its own, the
// error matches the cause of ctx, and not ErrTimeout. Any other error of f is
// returned as it is, no matter what has happened to the contexts meanwhile.
func Query(ctx context.Context, timeout time.Duration, f func(context.Context) error) error {
	panic("TODO: implement Query")
}

// Detach returns a context for work that has to go on after the request has ended,
// such as writing an audit record. It has the values of ctx, does not end with it,
// and ends after timeout.
func Detach(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	panic("TODO: implement Detach")
}

// ReadContext is conn.Read with a context. If ctx ends first, it stops waiting and
// returns the cause.
//
// Afterwards, the connection can be used as before: a context that ended during the
// call, or that ends later, must not affect the next read. The connection has no
// read deadline before the call. No goroutine may stay behind.
func ReadContext(ctx context.Context, conn net.Conn, p []byte) (int, error) {
	panic("TODO: implement ReadContext")
}
