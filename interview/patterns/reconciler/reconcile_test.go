package reconcile

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// start runs q in the background, and ends it with the test.
func start(t *testing.T, q *Queue) (stop func()) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		q.Run(ctx)
	}()
	return func() { cancel(); <-done }
}

func TestManyEventsOneRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		runs := make(map[string]int)
		q := New(4, time.Second, func(_ context.Context, key string) error {
			mu.Lock()
			defer mu.Unlock()
			runs[key]++
			return nil
		})
		for i := range 1000 {
			q.Add(fmt.Sprint(i % 10)) // before Run
		}
		stop := start(t, q)
		synctest.Wait()
		stop()
		if len(runs) != 10 {
			t.Errorf("%d keys have run; want 10", len(runs))
		}
		for key, n := range runs {
			if n != 1 {
				t.Errorf("key %s has run %d times; want once", key, n)
			}
		}
	})
}

func TestNeverTwoAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var now, most, runs atomic.Int64
		q := New(8, time.Second, func(context.Context, string) error {
			most.Store(max(most.Load(), now.Add(1)))
			defer now.Add(-1)
			time.Sleep(time.Second)
			runs.Add(1)
			return nil
		})
		stop := start(t, q)
		q.Add("a")
		time.Sleep(500 * time.Millisecond)
		for range 10 {
			q.Add("a") // while it runs
		}
		time.Sleep(10 * time.Second)
		stop()
		if most.Load() != 1 || runs.Load() != 2 {
			t.Errorf("%d runs, up to %d at once; want 2 and 1", runs.Load(), most.Load())
		}
	})
}

func TestWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var now, most atomic.Int64
		q := New(3, time.Second, func(context.Context, string) error {
			most.Store(max(most.Load(), now.Add(1)))
			defer now.Add(-1)
			time.Sleep(time.Second)
			return nil
		})
		stop := start(t, q)
		for i := range 9 {
			q.Add(fmt.Sprint(i))
		}
		time.Sleep(2500 * time.Millisecond)
		if now.Load() != 3 || most.Load() != 3 {
			t.Errorf("%d at once, up to %d; want 3", now.Load(), most.Load())
		}
		stop()
	})
}

func TestBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []time.Duration
		begin := time.Now()
		fail := 4
		q := New(2, time.Second, func(context.Context, string) error {
			at = append(at, time.Since(begin))
			if fail--; fail == 2 {
				panic("boom")
			}
			if fail >= 0 {
				return errors.New("not yet")
			}
			return nil
		})
		stop := start(t, q)
		q.Add("a")
		time.Sleep(time.Hour)
		synctest.Wait() // time that passes orders nothing
		if want := []time.Duration{0, 1 * time.Second, 3 * time.Second, 7 * time.Second, 15 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("the runs began at %v; want %v", at, want)
		}
		at, begin, fail = nil, time.Now(), 1 // the pause begins from the start again
		q.Add("a")
		time.Sleep(time.Hour)
		synctest.Wait() // time that passes orders nothing
		if want := []time.Duration{0, time.Second}; !slices.Equal(at, want) {
			t.Errorf("after a success, the runs began at %v; want %v", at, want)
		}
		at, begin, fail = nil, time.Now(), 12
		q.Add("a")
		time.Sleep(time.Hour)
		synctest.Wait() // time that passes orders nothing
		if n := len(at); n != 13 || at[12]-at[11] != 100*time.Second {
			t.Errorf("%d runs, and the last pause was %v; want 13 and 100s", n, at[n-1]-at[n-2])
		}
		stop()
	})
}

// A change during the pause must not wait for its end, and must not lead to two runs later.
func TestAddDuringThePause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []time.Duration
		begin := time.Now()
		q := New(1, time.Minute, func(context.Context, string) error {
			at = append(at, time.Since(begin))
			if len(at) == 1 {
				return errors.New("not yet")
			}
			return nil
		})
		stop := start(t, q)
		q.Add("a")
		time.Sleep(10 * time.Second)
		q.Add("a")
		time.Sleep(time.Hour)
		synctest.Wait() // time that passes orders nothing
		stop()
		if want := []time.Duration{0, 10 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("the runs began at %v; want %v", at, want)
		}
	})
}

func TestStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ended := false
		q := New(1, time.Second, func(ctx context.Context, _ string) error {
			<-ctx.Done()
			time.Sleep(time.Second) // cleans up
			ended = true
			return ctx.Err()
		})
		stop := start(t, q)
		q.Add("a")
		q.Add("b")
		synctest.Wait()
		stop()
		if !ended {
			t.Error("Run returned while a run was in progress")
		}
		q.Add("c") // must neither block nor panic
	})
}
