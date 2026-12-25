package breaker

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errDown     = errors.New("down")
	errNotFound = errors.New("not found")
)

func returns(err error) func(context.Context) error {
	return func(context.Context) error { return err }
}

type fixture struct {
	t *testing.T
	*Breaker
}

func open(t *testing.T) fixture {
	b := fixture{t, New(3, time.Minute, func(err error) bool { return !errors.Is(err, errNotFound) })}
	b.want("down", errDown, errDown)
	b.want("down", errDown, errDown)
	b.want("down", errDown, errDown)
	b.want("after three failures", nil, ErrOpen)
	return b
}

// want makes a call that returns result, and checks what comes out.
func (f fixture) want(when string, result, want error) {
	f.t.Helper()
	if err := f.Do(f.t.Context(), returns(result)); !errors.Is(err, want) || (want == nil) != (err == nil) {
		f.t.Errorf("%s: Do = %v; want %v", when, err, want)
	}
}

func TestOpensAndCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t)
		time.Sleep(time.Minute - 1)
		b.want("before the end of the cooldown", nil, ErrOpen)
		time.Sleep(time.Nanosecond)
		b.want("the first probe", errDown, errDown)
		b.want("after a failed probe", nil, ErrOpen)
		time.Sleep(time.Minute)
		b.want("the second probe", nil, nil)
		b.want("closed again", errDown, errDown)
		b.want("closed again", errDown, errDown)
		b.want("two failures are not three", nil, nil)
		b.want("a success begins from zero", errDown, errDown)
		b.want("a success begins from zero", errDown, errDown)
		b.want("not found is no failure, and shows that the service works", errNotFound, errNotFound)
		b.want("begins from zero", errDown, errDown)
		b.want("begins from zero", errDown, errDown)
		b.want("still closed", nil, nil)
	})
}

func TestOneProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t)
		time.Sleep(time.Minute)
		var calls, refused atomic.Int64
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				err := b.Do(t.Context(), func(context.Context) error {
					calls.Add(1)
					time.Sleep(time.Second)
					return nil
				})
				if errors.Is(err, ErrOpen) {
					refused.Add(1)
				}
			})
		}
		wg.Wait()
		if calls.Load() != 1 || refused.Load() != 19 {
			t.Errorf("%d probes and %d refused; want 1 and 19", calls.Load(), refused.Load())
		}
	})
}

// The caller gives up during the probe. That says nothing about the service, but the place has
// to be free again.
func TestCancelledCallsDoNotCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t)
		time.Sleep(time.Minute)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		for range 5 {
			if err := b.Do(ctx, returns(context.Canceled)); !errors.Is(err, context.Canceled) {
				t.Errorf("a probe whose caller has gone: %v; want Canceled", err)
			}
		}
		b.want("the next probe", nil, nil)
		for range 5 {
			_ = b.Do(ctx, returns(context.Canceled))
		}
		b.want("still closed", nil, nil)
	})
}

func TestPanicCounts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t)
		time.Sleep(time.Minute)
		func() {
			defer func() {
				if recover() != "boom" {
					t.Error("the panic did not reach the caller")
				}
			}()
			_ = b.Do(t.Context(), func(context.Context) error { panic("boom") })
		}()
		b.want("after a probe that panicked", nil, ErrOpen)
		time.Sleep(time.Minute)
		b.want("the next probe", nil, nil)
	})
}

// A slow call from before ends while the breaker is open, or after it has closed again.
func TestOldCallsChangeNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := fixture{t, New(1, time.Minute, nil)}
		var wg sync.WaitGroup
		slow := func(d time.Duration, err error) {
			wg.Go(func() {
				_ = b.Do(t.Context(), func(context.Context) error { time.Sleep(d); return err })
			})
		}
		slow(30*time.Second, nil)
		slow(90*time.Second, errDown)
		synctest.Wait()
		b.want("opens", errDown, errDown)
		time.Sleep(31 * time.Second)
		b.want("an old success must not close it", nil, ErrOpen)
		time.Sleep(30 * time.Second)
		b.want("the probe", nil, nil)
		time.Sleep(30 * time.Second)
		b.want("an old failure must not open it", nil, nil)
		wg.Wait()
	})
}
