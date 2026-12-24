package exercises

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// This test relies on the race detector, which make exercise always turns on. A
// counter without a lock often gives the right total by luck.
func TestSafeCounter(t *testing.T) {
	var counter SafeCounter
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			counter.Inc()
			if v := counter.Value(); v < 1 || v > 100 {
				t.Errorf("Value() = %d while counting to 100", v)
			}
		})
	}
	wg.Wait()
	if v := counter.Value(); v != 100 {
		t.Errorf("Value() = %d after 100 calls to Inc", v)
	}
}

func TestWorkerPool(t *testing.T) {
	double := func(x int) int { return x * 2 }
	for _, tt := range []struct {
		name    string
		workers int
		jobs    []int
		want    []int
	}{
		{"more jobs than workers", 3, []int{1, 2, 3, 4, 5}, []int{2, 4, 6, 8, 10}},
		{"more workers than jobs", 8, []int{1, 2}, []int{2, 4}},
		{"equal jobs", 2, []int{7, 7, 7}, []int{14, 14, 14}},
		{"no jobs", 3, nil, nil},
		{"no workers", 0, []int{1, 2, 3}, []int{2, 4, 6}},
		{"negative workers", -1, []int{1, 2, 3}, []int{2, 4, 6}},
	} {
		got := WorkerPool(tt.workers, tt.jobs, double)
		slices.Sort(got) // the order is not specified
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: WorkerPool = %v in some order; want %v", tt.name, got, tt.want)
		}
	}
}

func TestPoolIsConcurrentAndBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running, peak atomic.Int64
		start := time.Now()
		WorkerPool(3, []int{1, 2, 3, 4, 5, 6}, func(x int) int {
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(time.Second)
			running.Add(-1)
			return x * 2
		})
		if got := time.Since(start); got != 2*time.Second {
			t.Errorf("6 one-second jobs on 3 workers took %v; want 2s", got)
		}
		if peak.Load() != 3 {
			t.Errorf("peak concurrency %d; want 3", peak.Load())
		}
	})
}
