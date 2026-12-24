// Package drill holds the reference solutions.
package drill

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"
)

// Poll calls f once every interval until stop is called.
func Poll(interval time.Duration, f func()) (stop func()) {
	quit := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
				// Both channels can be ready, and select picks one at random.
				select {
				case <-quit:
					return
				default:
				}
				f()
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(quit) })
		<-done
	}
}

// First returns the first result without an error.
func First[T any](ctx context.Context, fs ...func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		val T
		err error
	}
	// One slot for each sender, so that a late one never blocks.
	results := make(chan result, len(fs))
	for _, f := range fs {
		go func() {
			val, err := f(ctx)
			results <- result{val, err}
		}()
	}
	var zero T
	var errs []error
	for range fs {
		select {
		case r := <-results:
			if r.err == nil {
				return r.val, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return zero, context.Cause(ctx)
		}
	}
	return zero, errors.Join(errs...)
}

// ErrExited is returned by Await when f neither returned nor panicked.
var ErrExited = errors.New("drill: the function ended its goroutine")

// PanicError is a panic that was turned into an error.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v", e.Value) }

// Await runs f on a new goroutine and returns its error.
func Await(f func() error) error {
	err := ErrExited // stays if nothing below runs to its end
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			// After runtime.Goexit, deferred functions run and recover is nil.
			if v := recover(); v != nil {
				err = &PanicError{Value: v, Stack: debug.Stack()}
			}
		}()
		err = f()
	}()
	<-done
	return err
}
