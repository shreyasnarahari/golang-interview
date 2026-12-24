// Package drill: three small functions that start goroutines. In each one, the
// hard part is the end and not the start.
package drill

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Poll calls f once every interval, starting one interval from now, until stop
// is called. Calls of f never overlap.
//
// When stop returns, f is not running and will not be called again. It waits for a
// call of f that is running, but not for the next interval. stop may be called more
// than once, and from several goroutines.
func Poll(interval time.Duration, f func()) (stop func()) {
	panic("TODO: implement Poll")
}

// First calls all fs at the same time and returns the first result that comes
// without an error. The context that it passes to them ends when First returns.
//
// If all of them fail, First returns all of their errors, joined. If ctx ends
// before there is a result, First returns the cause at once, even if some of the
// fs ignore their context. A function that returns late must not leave a
// goroutine behind for ever.
func First[T any](ctx context.Context, fs ...func(context.Context) (T, error)) (T, error) {
	panic("TODO: implement First")
}

// ErrExited is returned by Await when f neither returned nor panicked.
var ErrExited = errors.New("drill: the function ended its goroutine")

// PanicError is a panic that was turned into an error.
type PanicError struct {
	Value any    // what was passed to panic
	Stack []byte // of the goroutine that panicked
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v", e.Value) }

// Await runs f on a new goroutine and returns its error.
//
// If f panics, Await returns a *PanicError. If f ends the goroutine in another
// way (runtime.Goexit, which t.FailNow uses), it returns ErrExited.
func Await(f func() error) error {
	panic("TODO: implement Await")
}
