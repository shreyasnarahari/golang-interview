package cache

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type loader = func(context.Context) (string, error)

func returns(val string, delay time.Duration, calls *atomic.Int32) loader {
	return func(context.Context) (string, error) {
		calls.Add(1)
		time.Sleep(delay)
		return val, nil
	}
}

func get(t *testing.T, c *Cache[string, string], key, want string, load loader) {
	t.Helper()
	if got, err := c.GetOrLoad(t.Context(), key, load); got != want || err != nil {
		t.Errorf("GetOrLoad(%q) = %q, %v; want %q, nil", key, got, err, want)
	}
}

func Test1OneLoadForManyCallers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, string](10)
		var calls atomic.Int32
		load := returns("v", time.Second, &calls)
		start := time.Now()
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				time.Sleep(time.Duration(i) * 10 * time.Millisecond)
				get(t, c, "k", "v", load)
			})
		}
		wg.Wait()
		if d := time.Since(start); d != time.Second {
			t.Errorf("the callers were done after %v; want 1s", d)
		}
		get(t, c, "k", "v", load)
		if n := calls.Load(); n != 1 {
			t.Errorf("%d loads; want 1", n)
		}
	})
}

// Callers that arrive at the moment when the load ends must find either the call or
// the entry.
func Test1NoSecondLoadWhenTheFirstEnds(t *testing.T) {
	for range 200 {
		c := New[int, int](10)
		var calls atomic.Int32
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for range 5 {
					if v, err := c.GetOrLoad(t.Context(), 1, func(context.Context) (int, error) {
						return int(calls.Add(1)), nil
					}); v != 1 || err != nil {
						t.Errorf("GetOrLoad = %d, %v; want 1, nil", v, err)
					}
				}
			})
		}
		wg.Wait()
		if n := calls.Load(); n != 1 {
			t.Fatalf("%d loads; want 1", n)
		}
	}
}

type ctxKey struct{}

func Test2ACallerMayLeaveWithoutHarm(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, string](10)
		gone := errors.New("client went away")
		ctx, cancel := context.WithCancelCause(context.WithValue(t.Context(), ctxKey{}, "trace"))
		load := func(ctx context.Context) (string, error) {
			if ctx.Value(ctxKey{}) != "trace" {
				t.Error("the context of the load has lost its values")
			}
			select {
			case <-time.After(10 * time.Second):
				return "v", nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		start := time.Now()
		var wg sync.WaitGroup
		wg.Go(func() { // the first caller, who starts the load
			_, err := c.GetOrLoad(ctx, "k", load)
			if !errors.Is(err, gone) {
				t.Errorf("error = %v; want the cause %v", err, gone)
			}
			if d := time.Since(start); d != time.Second {
				t.Errorf("the cancelled caller returned after %v; want 1s", d)
			}
		})
		synctest.Wait()
		wg.Go(func() { get(t, c, "k", "v", load) })
		time.Sleep(time.Second)
		cancel(gone)
		wg.Wait()
		if d := time.Since(start); d != 10*time.Second {
			t.Errorf("the other caller had its value after %v; want 10s", d)
		}
	})
}

func Test3ErrorsAreNotKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, string](10)
		failure := errors.New("down")
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				_, err := c.GetOrLoad(t.Context(), "k", func(context.Context) (string, error) {
					time.Sleep(time.Second)
					return "half", failure
				})
				if !errors.Is(err, failure) {
					t.Errorf("error = %v; want %v", err, failure)
				}
			})
		}
		wg.Wait()
		if n := c.Len(); n != 0 {
			t.Errorf("Len = %d after an error; want 0", n)
		}
		var calls atomic.Int32
		get(t, c, "k", "v", returns("v", 0, &calls))
	})
}

func Test4APanicReleasesEverybody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, string](10)
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				_, err := c.GetOrLoad(t.Context(), "k", func(context.Context) (string, error) {
					time.Sleep(time.Second)
					panic("boom")
				})
				if pe, ok := errors.AsType[*PanicError](err); !ok || pe.Value != "boom" {
					t.Errorf("error = %v; want a *PanicError with boom", err)
				}
			})
		}
		wg.Wait()
		var calls atomic.Int32
		get(t, c, "k", "v", returns("v", 0, &calls))
	})
}

func Test5CapacityIsNeverExceeded(t *testing.T) {
	const capacity = 3
	c := New[string, string](capacity)
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() {
			key := strconv.Itoa(i)
			get(t, c, key, key, func(context.Context) (string, error) { return key, nil })
			if n := c.Len(); n > capacity {
				t.Errorf("Len = %d; want at most %d", n, capacity)
			}
		})
	}
	wg.Wait()
	if n := c.Len(); n != capacity {
		t.Errorf("Len = %d at the end; want %d", n, capacity)
	}
}

func Test5EvictsTheLeastRecentlyUsed(t *testing.T) {
	c := New[string, string](2)
	var calls atomic.Int32
	for _, key := range []string{"a", "b", "a", "c"} { // c pushes out b
		get(t, c, key, key, returns(key, 0, &calls))
	}
	get(t, c, "a", "a", returns("a", 0, &calls))
	if n := calls.Load(); n != 3 {
		t.Errorf("%d loads; want 3: a was used after b and has to stay", n)
	}
	get(t, c, "b", "b", returns("b", 0, &calls))
	if n := calls.Load(); n != 4 {
		t.Errorf("%d loads; want 4: b had to go", n)
	}
}

func Test6KeysDoNotWaitForEachOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, string](10)
		var calls atomic.Int32
		start := time.Now()
		var wg sync.WaitGroup
		for i := range 10 {
			key := strconv.Itoa(i)
			wg.Go(func() { get(t, c, key, key, returns(key, time.Second, &calls)) })
		}
		wg.Wait()
		if d := time.Since(start); d != time.Second {
			t.Errorf("10 loads of 1s for 10 keys took %v; want 1s", d)
		}
	})
}
