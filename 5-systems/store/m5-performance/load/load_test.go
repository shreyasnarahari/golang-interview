package load

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const ms = time.Millisecond

// All tests run in virtual time, so the numbers are exact.
func run(t *testing.T, cfg Config, do func(worker int) error) (rep Report) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) { rep = Run(t.Context(), cfg, do) })
	return rep
}

func TestSteady(t *testing.T) {
	var starts []time.Duration
	var begin time.Time
	synctest.Test(t, func(t *testing.T) {
		begin = time.Now()
		rep := Run(t.Context(), Config{Rate: 100, Duration: time.Second, Workers: 1}, func(int) error {
			starts = append(starts, time.Since(begin))
			time.Sleep(3 * ms)
			return nil
		})
		if rep.Sent != 100 || rep.Failed != 0 || len(rep.Latencies) != 100 {
			t.Fatalf("Sent %d, Failed %d, %d latencies; want 100, 0, 100", rep.Sent, rep.Failed, len(rep.Latencies))
		}
		if rep.Percentile(0) != 3*ms || rep.Percentile(100) != 3*ms {
			t.Errorf("latencies from %v to %v; want 3ms", rep.Percentile(0), rep.Percentile(100))
		}
		if rep.Elapsed != 993*ms {
			t.Errorf("Elapsed = %v; want 993ms", rep.Elapsed)
		}
	})
	for i, at := range starts {
		if want := time.Duration(i) * 10 * ms; at != want {
			t.Fatalf("request %d was sent after %v; want %v", i, at, want)
		}
	}
}

// Invariants 1 and 2. The system answers at once, except that it stops for one second in the
// middle. Whoever comes in that second has to wait for its end.
func TestAPauseIsNotHidden(t *testing.T) {
	for _, workers := range []int{1, 7, 200} {
		synctest.Test(t, func(t *testing.T) {
			begin := time.Now()
			rep := Run(t.Context(), Config{Rate: 100, Duration: 10 * time.Second, Workers: workers}, func(int) error {
				if at := time.Since(begin); at >= 5*time.Second && at < 6*time.Second {
					time.Sleep(6*time.Second - at)
				}
				return nil
			})
			if rep.Sent != 1000 {
				t.Fatalf("%d workers: %d requests were sent; want 1000", workers, rep.Sent)
			}
			// Of 1000 requests, the 100 in the pause waited 1000, 990, 980, ... 10 ms.
			for _, tt := range []struct {
				p    float64
				want time.Duration
			}{{50, 0}, {90, 0}, {90.1, 10 * ms}, {95, 500 * ms}, {99, 900 * ms}, {99.9, 990 * ms}, {100, 1000 * ms}} {
				if got := rep.Percentile(tt.p); got != tt.want {
					t.Errorf("%d workers: p%v = %v; want %v", workers, tt.p, got, tt.want)
				}
			}
		})
	}
}

// More than the system can do. The queue grows, and so does the latency.
func TestOverload(t *testing.T) {
	rep := run(t, Config{Rate: 1000, Duration: time.Second, Workers: 2}, func(int) error {
		time.Sleep(4 * ms) // so two workers manage 500 per second
		return nil
	})
	if rep.Sent != 1000 || rep.Elapsed.Round(10*ms) != 2*time.Second {
		t.Errorf("%d requests in %v; want 1000 in about 2s", rep.Sent, rep.Elapsed)
	}
	if got := rep.Percentile(100); got < 1000*ms || got > 1005*ms {
		t.Errorf("the slowest request took %v; it was due after 1s and done after 2s", got)
	}
}

// Invariant 3.
func TestFailures(t *testing.T) {
	var n atomic.Int64
	rep := run(t, Config{Rate: 1000, Duration: time.Second, Workers: 10}, func(int) error {
		if n.Add(1)%4 == 0 {
			return errors.New("no")
		}
		time.Sleep(ms)
		return nil
	})
	if rep.Sent != 1000 || rep.Failed != 250 || len(rep.Latencies) != 750 || rep.Percentile(1) != ms {
		t.Errorf("Sent %d, Failed %d, %d latencies, p1 %v; want 1000, 250, 750, 1ms: a quick error is no quick success",
			rep.Sent, rep.Failed, len(rep.Latencies), rep.Percentile(1))
	}
}

func TestWorkersDoNotOverlap(t *testing.T) {
	const workers = 5
	var busy [workers]atomic.Bool
	var used [workers]atomic.Int64
	run(t, Config{Rate: 1000, Duration: time.Second, Workers: workers}, func(w int) error {
		if busy[w].Swap(true) {
			t.Errorf("two calls for worker %d at the same time", w)
		}
		time.Sleep(20 * ms)
		busy[w].Store(false)
		used[w].Add(1)
		return nil
	})
	for w := range used {
		if used[w].Load() == 0 {
			t.Errorf("worker %d had nothing to do under full load", w)
		}
	}
}

func TestContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 95*ms)
		defer cancel()
		rep := Run(ctx, Config{Rate: 100, Duration: time.Hour, Workers: 3}, func(int) error {
			time.Sleep(7 * ms)
			return nil
		})
		if rep.Sent != 10 || rep.Elapsed > 100*ms {
			t.Errorf("%d requests in %v; want the 10 that were due before the context ended after 95ms", rep.Sent, rep.Elapsed)
		}
	})
}

func TestPercentile(t *testing.T) {
	r := Report{Latencies: []time.Duration{1, 2, 3, 4}}
	for p, want := range map[float64]time.Duration{0: 1, 25: 1, 25.1: 2, 50: 2, 75: 3, 99: 4, 100: 4} {
		if got := r.Percentile(p); got != want {
			t.Errorf("p%v of 1, 2, 3, 4 = %d; want %d", p, got, want)
		}
	}
	if got := (Report{}).Percentile(99); got != 0 {
		t.Errorf("p99 of nothing = %v; want 0", got)
	}
}
