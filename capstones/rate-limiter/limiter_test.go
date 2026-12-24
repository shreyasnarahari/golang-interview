package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// Acceptance tests for the rate-limiter capstone. They are RED by design
// until the stubs are implemented.
//
// Tests that depend on time run in a synctest bubble. Inside it time.Now and
// time.Sleep use a virtual clock, so an hour passes at once and to the
// nanosecond. Your implementation needs no injectable clock for this.

// admitted returns how many requests in a row are allowed.
func admitted(allow func() bool) (n int) {
	for n < 1000 && allow() {
		n++
	}
	return n
}

func TestTokenBucketBurstThenDeny(t *testing.T) {
	tb := NewTokenBucket(5, time.Minute)
	for i := range 5 {
		if !tb.Allow("user-1") {
			t.Fatalf("request %d should be allowed within burst of 5", i+1)
		}
	}
	if tb.Allow("user-1") {
		t.Fatal("request beyond the burst should be denied")
	}
}

func TestTokenBucketRefillsOverTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := NewTokenBucket(5, time.Minute)
		if got := admitted(func() bool { return tb.Allow("k") }); got != 5 {
			t.Fatalf("admitted %d; want the burst of 5", got)
		}
		time.Sleep(12*time.Second + time.Millisecond) // one token's worth
		if got := admitted(func() bool { return tb.Allow("k") }); got != 1 {
			t.Errorf("admitted %d after a fifth of the refill period; want 1", got)
		}
	})
}

func TestTokenBucketPerKeyIndependence(t *testing.T) {
	tb := NewTokenBucket(2, time.Minute)
	for i := range 2 {
		if !tb.Allow("a") {
			t.Fatalf("request %d for a should be allowed", i+1)
		}
	}
	if tb.Allow("a") {
		t.Fatal("a's bucket should be exhausted")
	}
	if !tb.Allow("b") {
		t.Fatal("b has its own bucket and should be allowed")
	}
}

func TestTokenBucketConcurrentHammering(t *testing.T) {
	const rate = 50
	// Refill is negligible over the test's lifetime, so exactly rate
	// requests must be allowed no matter how goroutines interleave.
	tb := NewTokenBucket(rate, time.Minute)
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 20 {
				if tb.Allow("hot-key") {
					allowed.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if got := allowed.Load(); got != rate {
		t.Fatalf("expected exactly %d allowed requests, got %d", rate, got)
	}
}

func TestTokenBucketEvictIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := NewTokenBucket(5, time.Minute)
		tb.Allow("a")
		tb.Allow("b")
		if got := tb.ActiveKeys(); got != 2 {
			t.Fatalf("ActiveKeys = %d; want 2", got)
		}
		time.Sleep(2 * time.Minute) // long enough for both buckets to refill
		tb.Allow("c")
		if n := tb.EvictIdle(3 * time.Minute); n != 0 {
			t.Errorf("evicted %d keys that were not idle for long enough", n)
		}
		if n := tb.EvictIdle(time.Minute); n != 2 {
			t.Errorf("evicted %d keys; want a and b", n)
		}
		if got := tb.ActiveKeys(); got != 1 {
			t.Errorf("ActiveKeys = %d after eviction; want only c", got)
		}
	})
}

func TestSlidingWindowBurstThenDeny(t *testing.T) {
	sw := NewSlidingWindow(5, time.Minute)
	for i := range 5 {
		if !sw.Allow("user-1") {
			t.Fatalf("request %d should be allowed within limit of 5", i+1)
		}
	}
	if sw.Allow("user-1") {
		t.Fatal("request beyond the limit should be denied")
	}
}

func TestSlidingWindowRefillsOverTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sw := NewSlidingWindow(4, time.Minute)
		if got := admitted(func() bool { return sw.Allow("k") }); got != 4 {
			t.Fatalf("admitted %d; want the limit of 4", got)
		}
		// Halfway through the next window, half of the previous one still counts.
		time.Sleep(90 * time.Second)
		if got := admitted(func() bool { return sw.Allow("k") }); got != 2 {
			t.Errorf("admitted %d after a window and a half; want 2", got)
		}
	})
}

func TestSlidingWindowPerKeyIndependence(t *testing.T) {
	sw := NewSlidingWindow(1, time.Minute)
	if !sw.Allow("a") {
		t.Fatal("first request for a should be allowed")
	}
	if sw.Allow("a") {
		t.Fatal("a's window should be full")
	}
	if !sw.Allow("b") {
		t.Fatal("b has its own window and should be allowed")
	}
}

func TestSlidingWindowConcurrentHammering(t *testing.T) {
	const limit = 100
	// The window never rolls during the test, so exactly limit requests
	// must be allowed no matter how goroutines interleave.
	sw := NewSlidingWindow(limit, time.Minute)
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 10 {
				if sw.Allow("hot-key") {
					allowed.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if got := allowed.Load(); got != limit {
		t.Fatalf("expected exactly %d allowed requests, got %d", limit, got)
	}
}

func TestSlidingWindowEvictIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sw := NewSlidingWindow(5, time.Minute)
		sw.Allow("a")
		sw.Allow("b")
		if got := sw.ActiveKeys(); got != 2 {
			t.Fatalf("ActiveKeys = %d; want 2", got)
		}
		time.Sleep(3 * time.Minute) // long enough for both windows to pass
		sw.Allow("c")
		if n := sw.EvictIdle(4 * time.Minute); n != 0 {
			t.Errorf("evicted %d keys that were not idle for long enough", n)
		}
		if n := sw.EvictIdle(time.Minute); n != 2 {
			t.Errorf("evicted %d keys; want a and b", n)
		}
		if got := sw.ActiveKeys(); got != 1 {
			t.Errorf("ActiveKeys = %d after eviction; want only c", got)
		}
	})
}

func TestSweeperEvictsIdleKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sw := NewSlidingWindow(5, time.Minute)
		sw.Allow("x")
		s := NewSweeper(sw, time.Second, 10*time.Second)
		defer s.Stop() // a second Stop must not panic or deadlock
		time.Sleep(time.Minute)
		if got := sw.ActiveKeys(); got != 1 {
			t.Errorf("ActiveKeys = %d before the quota is restored; want 1", got)
		}
		time.Sleep(2 * time.Minute)
		s.Stop()
		if got := sw.ActiveKeys(); got != 0 {
			t.Errorf("the sweeper left %d idle keys", got)
		}
	})
}

func TestLimitersImplementInterfaces(t *testing.T) {
	var _ Limiter = NewTokenBucket(1, time.Second)
	var _ Limiter = NewSlidingWindow(1, time.Second)
	var _ IdleEvictor = NewTokenBucket(1, time.Second)
	var _ IdleEvictor = NewSlidingWindow(1, time.Second)
}

func TestIdleDoesNotExceedBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := NewTokenBucket(5, time.Minute)
		tb.Allow("k")
		time.Sleep(time.Hour)
		if got := admitted(func() bool { return tb.Allow("k") }); got != 5 {
			t.Errorf("admitted %d after a long idle; want the burst of 5", got)
		}
	})
}

func TestWindowBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sw := NewSlidingWindow(10, time.Minute)
		admitted(func() bool { return sw.Allow("k") })
		time.Sleep(time.Minute + time.Millisecond)
		if got := admitted(func() bool { return sw.Allow("k") }); got > 1 {
			t.Errorf("admitted %d just after rollover; want at most 1", got)
		}
	})
}

type blockingEvictor struct{ entered, release chan struct{} }

func (b blockingEvictor) EvictIdle(time.Duration) int {
	b.entered <- struct{}{}
	<-b.release
	return 0
}

func TestSweeperStopWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ev := blockingEvictor{make(chan struct{}), make(chan struct{})}
		sw := NewSweeper(ev, time.Second, time.Second)
		<-ev.entered
		stopped := make(chan struct{})
		go func() { sw.Stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("Stop returned while a sweep was still running")
		default:
		}
		close(ev.release)
		<-stopped
	})
}

func TestEvictionNeverGrantsQuota(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, l := range []interface {
			Limiter
			IdleEvictor
		}{NewTokenBucket(5, time.Minute), NewSlidingWindow(5, time.Minute)} {
			total := 0
			for range 10 {
				total += admitted(func() bool { return l.Allow("k") })
				time.Sleep(6 * time.Millisecond)
				l.EvictIdle(5 * time.Millisecond)
			}
			if total != 5 {
				t.Errorf("%T admitted %d; want 5", l, total)
			}
		}
	})
}

func TestEvictsOnceHarmless(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb, sw := NewTokenBucket(5, time.Minute), NewSlidingWindow(5, time.Minute)
		tb.Allow("k")
		sw.Allow("k")
		time.Sleep(3 * time.Minute)
		if tb.EvictIdle(time.Second) != 1 || sw.EvictIdle(time.Second) != 1 {
			t.Error("keys with fully restored quota must be evicted")
		}
	})
}
