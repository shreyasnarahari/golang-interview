package group

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func after(d time.Duration, err error) func() error {
	return func() error {
		time.Sleep(d)
		return err
	}
}

func Test1WaitWaitsForEveryFunction(t *testing.T) {
	for name, first := range map[string]func() error{
		"error":  after(time.Second, errors.New("early")),
		"nil":    after(time.Second, nil),
		"goexit": func() error { runtime.Goexit(); return nil },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				g, _ := WithContext(t.Context())
				var finished atomic.Bool
				g.Go(first)
				g.Go(func() error { // ignores the context on purpose
					time.Sleep(time.Minute)
					finished.Store(true)
					return nil
				})
				_ = g.Wait()
				if !finished.Load() {
					t.Error("Wait returned while a function was still running")
				}
			})
		})
	}
}

func Test2FirstErrorWinsAndIsTheCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, second := errors.New("first"), errors.New("second")
		g, ctx := WithContext(t.Context())
		start := time.Now()
		var ended time.Duration
		g.Go(func() error {
			<-ctx.Done()
			ended = time.Since(start)
			return ctx.Err()
		})
		g.Go(after(2*time.Second, second)) // added first, fails later
		g.Go(after(1*time.Second, first))
		if err := g.Wait(); err != first {
			t.Errorf("Wait = %v; want %v", err, first)
		}
		if ended != time.Second {
			t.Errorf("the context ended after %v; want 1s, when the first error occurred", ended)
		}
		if cause := context.Cause(ctx); cause != first {
			t.Errorf("cause = %v; want %v", cause, first)
		}
	})
}

func Test2ContextEndsWithWait(t *testing.T) {
	g, ctx := WithContext(t.Context())
	g.Go(func() error { return nil })
	if err := g.Wait(); err != nil {
		t.Errorf("Wait = %v; want nil", err)
	}
	if ctx.Err() == nil {
		t.Error("the context is still alive after Wait")
	}
}

func Test3LimitIsReachedButNotExceeded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const limit = 3
		var g Group
		g.SetLimit(limit)
		var running, highest atomic.Int32
		start := time.Now()
		for i := range 4 * limit {
			g.Go(func() error {
				now := running.Add(1)
				for old := highest.Load(); now > old && !highest.CompareAndSwap(old, now); old = highest.Load() {
				}
				time.Sleep(time.Second)
				running.Add(-1)
				if i%2 == 0 { // a failing function must give its slot back too
					return errors.New("even")
				}
				return nil
			})
			if i == limit-1 && time.Since(start) != 0 {
				t.Errorf("Go blocked before the limit was reached")
			}
			if i == limit && time.Since(start) != time.Second {
				t.Errorf("Go number %d returned after %v; want it to wait 1s for a slot", i+1, time.Since(start))
			}
		}
		_ = g.Wait()
		if n := highest.Load(); n != limit {
			t.Errorf("up to %d functions ran at once; want exactly %d", n, limit)
		}
	})
}

func recovered(f func()) (v any) {
	defer func() { v = recover() }()
	f()
	return nil
}

func Test4PanicResurfacesInWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type custom struct{ code int }
		want := &custom{42}
		g, ctx := WithContext(t.Context())
		g.SetLimit(2)
		var finished atomic.Bool
		g.Go(func() error { panic(want) })
		g.Go(func() error {
			<-ctx.Done() // a panic must end the context as well
			time.Sleep(time.Minute)
			finished.Store(true)
			return errors.New("later error")
		})
		got := recovered(func() {
			err := g.Wait()
			t.Errorf("Wait returned %v; want a panic", err)
		})
		if got != want {
			t.Errorf("recovered %v (%T); want the original value", got, got)
		}
		if !finished.Load() {
			t.Error("Wait panicked while a function was still running")
		}
	})
}

func Test4PanicComesBeforeAnError(t *testing.T) {
	var g Group
	failed := make(chan struct{})
	g.Go(func() error {
		defer close(failed)
		return errors.New("first")
	})
	g.Go(func() error {
		<-failed
		panic("second")
	})
	if got := recovered(func() { _ = g.Wait() }); got != "second" {
		t.Errorf("recovered %v; want the panic, although an error came first", got)
	}
}

func TestZeroGroup(t *testing.T) {
	var g Group
	want := errors.New("x")
	g.Go(func() error { return want })
	if err := g.Wait(); err != want {
		t.Errorf("Wait = %v; want %v", err, want)
	}
}
