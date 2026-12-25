package watch

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New("one")
		if v, n := s.Get(); v != "one" || n != 1 {
			t.Errorf("Get = %q, %d; want one, 1", v, n)
		}
		over, cancel := context.WithCancel(t.Context())
		cancel()
		if v, n, err := s.Wait(over, 1); v != "one" || n != 1 || err != nil {
			t.Errorf("a version that is there already: %q, %d, %v", v, n, err)
		}
		var wg sync.WaitGroup
		for i := range 100 {
			wg.Go(func() {
				want := uint64(2 + i%2) // 2 or 3
				v, n, err := s.Wait(t.Context(), want)
				if err != nil || n < want || n == 2 && v != "two" || n == 3 && v != "three" {
					t.Errorf("Wait(%d) = %q, %d, %v", want, v, n, err)
				}
			})
		}
		synctest.Wait()
		if n, err := s.Set("two"); n != 2 || err != nil {
			t.Errorf("Set = %d, %v; want 2", n, err)
		}
		synctest.Wait()
		_, _ = s.Set("three")
		wg.Wait()
	})
}

func TestPatience(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(1)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		begin := time.Now()
		if _, _, err := s.Wait(ctx, 2); !errors.Is(err, context.DeadlineExceeded) || time.Since(begin) != time.Second {
			t.Errorf("Wait = %v after %v; want DeadlineExceeded after 1s", err, time.Since(begin))
		}
	})
}

func TestClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(1)
		_, _ = s.Set(2)
		result := make(chan error, 1)
		go func() {
			_, _, err := s.Wait(context.Background(), 3)
			result <- err
		}()
		synctest.Wait()
		s.Close()
		s.Close()
		if err := <-result; !errors.Is(err, ErrClosed) {
			t.Errorf("whoever waits when it is closed gets %v; want ErrClosed", err)
		}
		if v, n, err := s.Wait(t.Context(), 2); v != 2 || n != 2 || err != nil {
			t.Errorf("a version that is there: %d, %d, %v after Close; want 2, 2, nil", v, n, err)
		}
		if _, err := s.Set(3); !errors.Is(err, ErrClosed) {
			t.Errorf("Set after Close = %v; want ErrClosed", err)
		}
		if v, n := s.Get(); v != 2 || n != 2 {
			t.Errorf("Get = %d, %d after a refused Set; want 2, 2", v, n)
		}
	})
}

// The change comes at the moment at which somebody begins to wait, again and again.
func TestChangeWhileSomebodyBeginsToWait(t *testing.T) {
	for round := range 4000 {
		s := New(0)
		var ready atomic.Int64
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				ready.Add(1)
				if _, _, err := s.Wait(ctx, 2); err != nil {
					t.Errorf("round %d: %v; version 2 is there", round, err)
				}
			})
		}
		for ready.Load() < 3 {
		}
		for range rand.IntN(100) { // a little later, and not always the same
			ready.Load()
		}
		_, _ = s.Set(1)
		wg.Wait()
		if t.Failed() {
			return
		}
	}
}

// Followers see versions that only go up, and in the end the last one. A wakeup that is lost
// leaves one of them behind.
func TestNobodyMissesTheEnd(t *testing.T) {
	const last = 3000
	s := New(uint64(1))
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			seen := uint64(0)
			for seen < last {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				v, n, err := s.Wait(ctx, seen+1)
				cancel()
				if err != nil || v != n || n <= seen {
					t.Errorf("after version %d: value %d, version %d, %v", seen, v, n, err)
					return
				}
				seen = n
			}
		})
	}
	for v := uint64(2); v <= last; v++ {
		if _, err := s.Set(v); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}
