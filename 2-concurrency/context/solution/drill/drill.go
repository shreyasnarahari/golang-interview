// Package drill holds the reference solutions.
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
func Query(ctx context.Context, timeout time.Duration, f func(context.Context) error) error {
	// ctx.Err() only says "deadline exceeded", and there may be two deadlines.
	// The cause says which one it was.
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, ErrTimeout)
	defer cancel()
	err := f(ctx)
	if err != nil && ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		return context.Cause(ctx)
	}
	return err
}

// Detach returns a context for work that has to go on after the request has ended.
func Detach(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), timeout)
}

// ReadContext is conn.Read with a context.
func ReadContext(ctx context.Context, conn net.Conn, p []byte) (int, error) {
	interrupted := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(interrupted)
		_ = conn.SetReadDeadline(time.Now()) // wakes up the Read
	})
	n, err := conn.Read(p)
	if stop() {
		return n, err // the function will never run
	}
	// It has run or is running. Wait, so that it cannot set the deadline after we
	// have taken it back.
	<-interrupted
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		return n, err
	}
	if err == nil {
		return n, nil // the data was faster
	}
	return n, context.Cause(ctx)
}
