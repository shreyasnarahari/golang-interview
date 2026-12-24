package exercises

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestParallelSum(t *testing.T) {
	double := func(n int) int { return 2 * n }
	oneToTen := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for _, tt := range []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"even split", oneToTen, 2, 110},
		{"uneven split", oneToTen, 3, 110},
		{"one worker", oneToTen, 1, 110},
		{"more workers than numbers", []int{1, 2}, 5, 6},
		{"no workers", oneToTen, 0, 110},
		{"no numbers", nil, 3, 0},
	} {
		if got := ParallelSum(tt.nums, tt.workers, double); got != tt.want {
			t.Errorf("%s: ParallelSum = %d; want %d", tt.name, got, tt.want)
		}
	}
}

// The clock in a synctest bubble is virtual, so a call to f takes exactly one
// second, and the total shows how many calls ran side by side.
func TestParallelSumIsConcurrentAndBounded(t *testing.T) {
	for _, tt := range []struct {
		numbers, workers int
		want             time.Duration
		peak             int64
	}{
		{12, 4, 3 * time.Second, 4},
		{10, 4, 3 * time.Second, 4},
		{2, 5, 1 * time.Second, 2},
		{3, 1, 3 * time.Second, 1},
	} {
		synctest.Test(t, func(t *testing.T) {
			var running, peak atomic.Int64
			start := time.Now()
			ParallelSum(make([]int, tt.numbers), tt.workers, func(int) int {
				n := running.Add(1)
				defer running.Add(-1)
				for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
				}
				time.Sleep(time.Second)
				return 0
			})
			if got := time.Since(start); got != tt.want {
				t.Errorf("%d one-second calls on %d workers took %v; want %v", tt.numbers, tt.workers, got, tt.want)
			}
			if got := peak.Load(); got != tt.peak {
				t.Errorf("%d numbers on %d workers: %d calls at once; want %d", tt.numbers, tt.workers, got, tt.peak)
			}
		})
	}
}

// In a bubble, a receive that waits forever fails at once instead of hanging.
func TestNonBlockingReceive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check := func(state string, ch <-chan int, wantVal int, wantOK bool) {
			t.Helper()
			if val, ok := NonBlockingReceive(ch); val != wantVal || ok != wantOK {
				t.Errorf("%s: got %d, %v; want %d, %v", state, val, ok, wantVal, wantOK)
			}
		}
		ch := make(chan int, 2)
		check("empty", ch, 0, false)
		ch <- 42
		check("one value", ch, 42, true)
		check("empty again", ch, 0, false)
		ch <- 0
		check("the value 0", ch, 0, true)
		ch <- 7
		close(ch)
		check("closed with a value left", ch, 7, true)
		check("closed and empty", ch, 0, false)
		check("nil channel", nil, 0, false)
	})
}
