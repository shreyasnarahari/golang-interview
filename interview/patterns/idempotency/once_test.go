package once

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

var paid = Response{200, "paid"}

func pay(charges *atomic.Int64) func(context.Context) (Response, error) {
	return func(context.Context) (Response, error) {
		charges.Add(1)
		time.Sleep(time.Second)
		return paid, nil
	}
}

func TestReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(time.Hour)
		var charges atomic.Int64
		for i := range 3 {
			r, replayed, err := s.Do(t.Context(), "k", "10 EUR", pay(&charges))
			if r != paid || replayed != (i > 0) || err != nil {
				t.Errorf("call %d = %v, %t, %v", i, r, replayed, err)
			}
		}
		if _, _, err := s.Do(t.Context(), "k", "99 EUR", pay(&charges)); !errors.Is(err, ErrMismatch) {
			t.Errorf("the same key for another amount: %v; want ErrMismatch", err)
		}
		if _, replayed, _ := s.Do(t.Context(), "other", "10 EUR", pay(&charges)); replayed || charges.Load() != 2 {
			t.Errorf("another key: replayed %t, %d charges; want false, 2", replayed, charges.Load())
		}
	})
}

func TestAtTheSameMoment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(time.Hour)
		var charges, fresh atomic.Int64
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				r, replayed, err := s.Do(t.Context(), "k", "f", pay(&charges))
				if r != paid || err != nil {
					t.Errorf("Do = %v, %v", r, err)
				}
				if !replayed {
					fresh.Add(1)
				}
			})
		}
		synctest.Wait()
		if _, _, err := s.Do(t.Context(), "k", "another", pay(&charges)); !errors.Is(err, ErrMismatch) {
			t.Errorf("another request while the first one runs: %v; want ErrMismatch", err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()
		begin := time.Now()
		if _, _, err := s.Do(ctx, "k", "f", pay(&charges)); !errors.Is(err, context.DeadlineExceeded) || time.Since(begin) != 100*time.Millisecond {
			t.Errorf("whoever waits and has no time: %v after %v; want DeadlineExceeded after 100ms", err, time.Since(begin))
		}
		wg.Wait()
		if charges.Load() != 1 || fresh.Load() != 1 {
			t.Errorf("20 requests at once: %d charges, %d of them not replayed; want 1 and 1", charges.Load(), fresh.Load())
		}
	})
}

func TestFailuresAreNotStored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(time.Hour)
		declined := errors.New("bank is closed")
		var calls atomic.Int64
		op := func(context.Context) (Response, error) {
			time.Sleep(time.Second)
			switch calls.Add(1) {
			case 1:
				return Response{}, declined
			case 2:
				panic("boom")
			}
			return paid, nil
		}
		var failed, panicked, good atomic.Int64
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				defer func() {
					if recover() != nil {
						panicked.Add(1)
					}
				}()
				r, _, err := s.Do(t.Context(), "k", "f", op)
				switch {
				case errors.Is(err, declined):
					failed.Add(1)
				case err == nil && r == paid:
					good.Add(1)
				}
			})
		}
		wg.Wait()
		if calls.Load() != 3 || failed.Load() != 1 || panicked.Load() != 1 || good.Load() != 8 {
			t.Errorf("%d calls, %d errors, %d panics, %d good; want 3, 1, 1, 8", calls.Load(), failed.Load(), panicked.Load(), good.Load())
		}
	})
}

// The client hangs up in the middle of the payment. The payment goes on, and the next request
// gets its result.
func TestTheClientGoesAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(time.Hour)
		type key struct{}
		ctx, cancel := context.WithCancel(context.WithValue(t.Context(), key{}, "trace"))
		go func() {
			time.Sleep(100 * time.Millisecond)
			cancel()
		}()
		_, _, _ = s.Do(ctx, "k", "f", func(ctx context.Context) (Response, error) {
			select {
			case <-ctx.Done():
				return Response{}, ctx.Err()
			case <-time.After(time.Second):
			}
			if ctx.Value(key{}) != "trace" {
				t.Error("op does not see the values of the context")
			}
			return paid, nil
		})
		var charges atomic.Int64
		if r, replayed, err := s.Do(t.Context(), "k", "f", pay(&charges)); r != paid || !replayed || err != nil {
			t.Errorf("after the client went away: %v, %t, %v; want the stored result", r, replayed, err)
		}
	})
}

func TestForgetting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(time.Hour)
		var charges atomic.Int64
		for i := range 5000 {
			_, _, _ = s.Do(t.Context(), strconv.Itoa(i), "f", func(context.Context) (Response, error) { return paid, nil })
		}
		time.Sleep(59 * time.Minute)
		if _, replayed, _ := s.Do(t.Context(), "7", "f", pay(&charges)); !replayed {
			t.Error("a result was forgotten too early")
		}
		time.Sleep(2 * time.Minute)
		if _, replayed, _ := s.Do(t.Context(), "7", "f", pay(&charges)); replayed {
			t.Error("a result is still there after an hour")
		}
		if n := s.Len(); n > 1 {
			t.Errorf("%d keys are in memory after their time; want 1", n)
		}
		time.Sleep(2 * time.Hour) // nothing is left to do for anybody
	})
}
