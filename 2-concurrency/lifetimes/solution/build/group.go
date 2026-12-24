// Package group is the reference solution.
package group

import (
	"context"
	"fmt"
	"sync"
)

// Group is a set of goroutines that belong together.
type Group struct {
	cancel context.CancelCauseFunc // nil for the zero value
	slots  chan struct{}           // nil without a limit
	wg     sync.WaitGroup

	mu       sync.Mutex
	err      error // the first one
	panicked bool
	value    any // of the first panic
}

// WithContext returns a new Group and a context derived from ctx.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancel: cancel}, ctx
}

// SetLimit limits how many functions run at once.
func (g *Group) SetLimit(n int) {
	g.slots = make(chan struct{}, n)
}

// Go calls f on a new goroutine.
func (g *Group) Go(f func() error) {
	if g.slots != nil {
		g.slots <- struct{}{}
	}
	// The deferred calls run after a return, after a panic and after
	// runtime.Goexit. In each case the slot is given back first.
	g.wg.Go(func() {
		defer func() {
			if g.slots != nil {
				<-g.slots
			}
		}()
		defer func() {
			if v := recover(); v != nil {
				g.fail(fmt.Errorf("panic: %v", v), true, v)
			}
		}()
		if err := f(); err != nil {
			g.fail(err, false, nil)
		}
	})
}

func (g *Group) fail(err error, panicked bool, value any) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.err == nil {
		g.err = err
		if g.cancel != nil {
			g.cancel(err)
		}
	}
	if panicked && !g.panicked {
		g.panicked, g.value = true, value
	}
}

// Wait waits for all functions and returns the first error.
func (g *Group) Wait() error {
	g.wg.Wait()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cancel != nil {
		g.cancel(nil) // releases the context; has no effect after an error
	}
	if g.panicked {
		panic(g.value)
	}
	return g.err
}
