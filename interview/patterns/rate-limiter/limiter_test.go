package limiter

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestBurstAndRate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(10, 5)
		allow := func(want bool, wantWait time.Duration) {
			t.Helper()
			ok, wait := l.Allow("a")
			if ok != want || (wait-wantWait).Abs() > time.Microsecond {
				t.Errorf("Allow = %t, %v; want %t, %v", ok, wait, want, wantWait)
			}
		}
		for range 5 {
			allow(true, 0)
		}
		allow(false, 100*time.Millisecond)
		allow(false, 100*time.Millisecond) // whoever is refused does not pay
		time.Sleep(60 * time.Millisecond)
		allow(false, 40*time.Millisecond)
		time.Sleep(40*time.Millisecond + time.Microsecond)
		allow(true, 0) // the parts of a token add up
		allow(false, 100*time.Millisecond)
		time.Sleep(time.Hour)
		for range 5 { // and no more than that
			allow(true, 0)
		}
		allow(false, 100*time.Millisecond)
		if ok, _ := l.Allow("b"); !ok {
			t.Error("another client has to wait because of the first one")
		}
	})
}

// Somebody who asks a thousand times per second gets the rate, and not less.
func TestNothingIsLostBetweenCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(7, 1)
		n := 0
		for range 10_000 {
			if ok, _ := l.Allow("a"); ok {
				n++
			}
			time.Sleep(time.Millisecond)
		}
		if n < 70 || n > 71 {
			t.Errorf("%d requests in 10s with 7 per second; want 70 or 71", n)
		}
	})
}

func TestMemory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(1, 2)
		for i := range 200_000 {
			l.Allow(strconv.Itoa(i)) // full again after one second
			if i%1000 == 0 {
				time.Sleep(100 * time.Millisecond)
			}
			if i%10_000 == 9999 {
				if n := l.Len(); n > 2*11_000+1000 {
					t.Fatalf("%d buckets after %d clients; at most 11,000 are not full", n, i+1)
				}
			}
		}
		// A client that is being limited must not get a new bucket by being forgotten.
		l.Allow("greedy")
		l.Allow("greedy")
		for i := range 5000 {
			l.Allow("x" + strconv.Itoa(i))
		}
		if ok, _ := l.Allow("greedy"); ok {
			t.Error("a client got a full bucket because others came")
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	l := New(0.001, 100)
	var n atomic.Int64
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 1000 {
				if ok, _ := l.Allow("shared"); ok {
					n.Add(1)
				}
				l.Allow(strconv.Itoa(g*1000 + i))
			}
		})
	}
	wg.Wait()
	if n.Load() != 100 {
		t.Errorf("%d of 8000 requests were allowed; want the burst of 100", n.Load())
	}
}
