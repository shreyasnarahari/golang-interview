package batcher

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const maxDelay = 10 * time.Second

// recorder is a consumer that remembers when it got what.
type recorder struct {
	mu      sync.Mutex
	start   time.Time
	batches [][]int
	log     []string
}

func newRecorder() *recorder { return &recorder{start: time.Now()} }

func (r *recorder) consume(batch []int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches = append(r.batches, batch)
	r.log = append(r.log, fmt.Sprintf("%v@%v", batch, time.Since(r.start)))
}

func (r *recorder) want(t *testing.T, log ...string) {
	t.Helper()
	synctest.Wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.Equal(r.log, log) {
		t.Errorf("delivered %q\n     want %q", r.log, log)
	}
}

func add(t *testing.T, b *Batcher[int], items ...int) {
	t.Helper()
	for _, item := range items {
		if !b.Add(item) {
			t.Fatalf("Add(%d) = false; want true", item)
		}
	}
}

func Test2And3FullBatchesGoAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder()
		b := New(3, maxDelay, r.consume)
		defer b.Close()
		add(t, b, 1, 2, 3, 4, 5, 6, 7)
		r.want(t, "[1 2 3]@0s", "[4 5 6]@0s")
	})
}

func Test3TheFirstItemStartsTheDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder()
		b := New(100, maxDelay, r.consume)
		defer b.Close()
		time.Sleep(3 * time.Second)
		for i := range 5 { // at 3s, 7s, 11s, 15s, 19s
			add(t, b, i)
			time.Sleep(4 * time.Second)
		}
		time.Sleep(time.Minute)
		r.want(t, "[0 1 2]@13s", "[3 4]@25s")
	})
}

func Test3AFullBatchStopsItsTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder()
		b := New(2, maxDelay, r.consume)
		defer b.Close()
		add(t, b, 1)
		time.Sleep(6 * time.Second)
		add(t, b, 2, 3) // 3 may wait until 16s, and not only until 10s
		time.Sleep(time.Minute)
		r.want(t, "[1 2]@6s", "[3]@16s")
	})
}

func Test4CloseDeliversTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var finished atomic.Int32
		b := New(3, maxDelay, func(batch []int) {
			time.Sleep(time.Second)
			finished.Add(int32(len(batch)))
		})
		add(t, b, 1, 2)
		b.Close()
		if n := finished.Load(); n != 2 {
			t.Errorf("the consumer had finished %d items when Close returned; want 2", n)
		}
		b.Close()
		if b.Add(3) {
			t.Error("Add after Close = true; want false")
		}
	})
}

func Test4CloseOfAnEmptyBatcherDeliversNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder()
		b := New(2, maxDelay, r.consume)
		add(t, b, 1, 2)
		time.Sleep(time.Minute)
		b.Close()
		r.want(t, "[1 2]@0s")
	})
}

func Test5DeliveredBatchesDoNotChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder()
		b := New(3, maxDelay, r.consume)
		add(t, b, 1, 2, 3, 4, 5, 6, 7, 8)
		b.Close()
		if got := fmt.Sprint(r.batches); got != "[[1 2 3] [4 5 6] [7 8]]" {
			t.Errorf("the batches are now %s", got)
		}
		// The consumer may also write to them, or append.
		_ = append(r.batches[0], 99)
		if got := fmt.Sprint(r.batches[1:]); got != "[[4 5 6] [7 8]]" {
			t.Errorf("appending to one batch changed another: %s", got)
		}
	})
}

// Adds and a Close overlap. Every accepted item must arrive once and in order.
func Test1NothingIsLostOrRepeated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const senders = 8
		var got [senders][]int
		b := New(5, time.Millisecond, func(batch [][2]int) {
			if n := len(batch); n < 1 || n > 5 {
				t.Errorf("a batch of %d items; want 1 to 5", n)
			}
			for _, item := range batch {
				got[item[0]] = append(got[item[0]], item[1])
			}
			time.Sleep(time.Microsecond)
		})
		var accepted [senders]int
		var wg sync.WaitGroup
		for s := range senders {
			wg.Go(func() {
				for b.Add([2]int{s, accepted[s]}) {
					accepted[s]++
				}
			})
		}
		time.Sleep(100 * time.Microsecond)
		b.Close()
		wg.Wait()
		for s := range senders {
			want := make([]int, accepted[s])
			for i := range want {
				want[i] = i
			}
			if !slices.Equal(got[s], want) {
				t.Errorf("sender %d: %d items accepted, but %v arrived", s, accepted[s], got[s])
			}
			if accepted[s] == 0 {
				t.Errorf("sender %d added nothing, so the test shows nothing", s)
			}
		}
	})
}
