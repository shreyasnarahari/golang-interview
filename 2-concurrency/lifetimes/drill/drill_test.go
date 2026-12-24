package drill

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestPollCallsUntilStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		stop := Poll(time.Second, func() { calls.Add(1) })
		time.Sleep(time.Second - time.Nanosecond)
		synctest.Wait()
		if n := calls.Load(); n != 0 {
			t.Errorf("%d calls before the first interval ended; want 0", n)
		}
		time.Sleep(2*time.Second + time.Nanosecond)
		synctest.Wait()
		if n := calls.Load(); n != 3 {
			t.Errorf("%d calls after 3 intervals; want 3", n)
		}
		stop()
		time.Sleep(time.Minute)
		if n := calls.Load(); n != 3 {
			t.Errorf("%d calls after stop; want none", n-3)
		}
	})
}

func TestPollStopWaitsForTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running atomic.Bool
		stop := Poll(time.Second, func() {
			running.Store(true)
			time.Sleep(5 * time.Second)
			running.Store(false)
		})
		time.Sleep(3 * time.Second) // in the middle of the first call
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				stop()
				if running.Load() {
					t.Error("f is running after stop returned")
				}
			})
		}
		wg.Wait()
		stop()
	})
}

func TestPollStopsBetweenCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stop := Poll(time.Hour, func() {})
		time.Sleep(time.Second)
		start := time.Now()
		stop()
		if d := time.Since(start); d != 0 {
			t.Errorf("stop returned after %v although f was not running", d)
		}
	})
}

func value(delay time.Duration, val int, err error) func(context.Context) (int, error) {
	return func(ctx context.Context) (int, error) {
		select {
		case <-time.After(delay):
			return val, err
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}

func TestFirstReturnsTheFirstSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		got, err := First(t.Context(),
			value(1*time.Second, 1, errors.New("fails first")),
			value(3*time.Second, 3, nil),
			value(2*time.Second, 2, nil),
		)
		if got != 2 || err != nil {
			t.Errorf("First = %d, %v; want 2, nil", got, err)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("returned after %v; want 2s", d)
		}
	})
}

func TestFirstLeavesNobodyBehind(t *testing.T) {
	// The bubble fails the test if a goroutine is blocked for ever at the end.
	synctest.Test(t, func(t *testing.T) {
		var cancelled atomic.Bool
		obedient := func(ctx context.Context) (int, error) {
			<-ctx.Done()
			cancelled.Store(true)
			return 0, ctx.Err()
		}
		stubborn := func(context.Context) (int, error) {
			time.Sleep(time.Hour)
			return 9, nil
		}
		if got, err := First(t.Context(), value(0, 1, nil), obedient, stubborn, stubborn); got != 1 || err != nil {
			t.Errorf("First = %d, %v; want 1, nil", got, err)
		}
		synctest.Wait()
		if !cancelled.Load() {
			t.Error("the context of the other functions did not end")
		}
		time.Sleep(2 * time.Hour) // the stubborn ones finish now
	})
}

func TestFirstReportsEveryError(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	_, err := First(t.Context(), value(0, 1, a), value(0, 2, b))
	if !errors.Is(err, a) || !errors.Is(err, b) {
		t.Errorf("error = %v; want both a and b", err)
	}
}

func TestFirstObeysItsCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("client went away")
		ctx, cancel := context.WithCancelCause(t.Context())
		time.AfterFunc(time.Second, func() { cancel(cause) })
		start := time.Now()
		_, err := First(ctx, func(context.Context) (int, error) {
			time.Sleep(time.Hour)
			return 0, nil
		})
		if !errors.Is(err, cause) {
			t.Errorf("error = %v; want the cause %v", err, cause)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("returned after %v; want 1s", d)
		}
		time.Sleep(2 * time.Hour) // until the function has ended too
	})
}

func TestAwait(t *testing.T) {
	want := errors.New("failed")
	if err := Await(func() error { return want }); err != want {
		t.Errorf("error = %v; want %v", err, want)
	}
	if err := Await(func() error { return nil }); err != nil {
		t.Errorf("error = %v; want nil", err)
	}
}

func explode() error {
	var none []int
	return fmt.Errorf("cannot happen: %d", none[len(none)])
}

func TestAwaitReturnsAPanicAsAnError(t *testing.T) {
	err := Await(explode)
	pe, ok := errors.AsType[*PanicError](err)
	if !ok {
		t.Fatalf("error = %v (%T); want a *PanicError", err, err)
	}
	if _, ok := pe.Value.(runtime.Error); !ok {
		t.Errorf("Value = %v (%T); want the runtime.Error itself", pe.Value, pe.Value)
	}
	if !strings.Contains(string(pe.Stack), "explode") {
		t.Errorf("the stack does not show where it happened:\n%s", pe.Stack)
	}
}

func TestAwaitNoticesGoexit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		err := Await(func() error {
			runtime.Goexit()
			return nil
		})
		if !errors.Is(err, ErrExited) {
			t.Errorf("error = %v; want ErrExited", err)
		}
	})
}
