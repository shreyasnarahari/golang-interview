package stats

import (
	"errors"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"testing"
	"time"
)

func open(t testing.TB) *Stats {
	t.Helper()
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func want(t *testing.T, s *Stats, want Summary) {
	t.Helper()
	got, err := s.Summary()
	if err != nil || got.Count != want.Count || math.Abs(got.Mean-want.Mean) > 1e-9 || got.Max != want.Max {
		t.Errorf("Summary = %+v, %v; want %+v", got, err, want)
	}
}

// Invariant 1, with a Summary at random places, in the middle of a batch too.
func TestResults(t *testing.T) {
	s := open(t)
	want(t, s, Summary{})
	var sum float64
	largest := math.Inf(-1)
	for i := 1; i <= 3000; i++ {
		v := -rand.Float64() * 100 // a maximum below 0 is a maximum too
		if err := s.Add(v); err != nil {
			t.Fatal(err)
		}
		sum += v
		largest = max(largest, v)
		if rand.IntN(100) == 0 || i == 1 {
			want(t, s, Summary{i, sum / float64(i), largest})
		}
	}
	want(t, s, Summary{3000, sum / 3000, largest})
	want(t, s, Summary{3000, sum / 3000, largest})
}

// Invariant 2.
func TestBatches(t *testing.T) {
	s := open(t)
	before := calls()
	const n = 100_000
	for i := range n {
		if err := s.Add(float64(i)); err != nil {
			t.Fatal(err)
		}
	}
	if used := calls() - before; used > n/BatchSize+1 {
		t.Errorf("%d values took %d calls of C; want at most %d", n, used, n/BatchSize+1)
	}
	want(t, s, Summary{n, (n - 1) / 2.0, n - 1})
	if n := testing.AllocsPerRun(1000, func() { _ = s.Add(1) }); n > 0 {
		t.Errorf("Add allocates %v times", n)
	}
}

// Invariant 3. The caller learns which value was wrong, and the others are not affected.
func TestInvalidValues(t *testing.T) {
	s := open(t)
	for range 10 {
		for _, v := range []float64{1, math.NaN(), 2, math.Inf(1), 3, math.Inf(-1)} {
			err := s.Add(v)
			if bad := math.IsNaN(v) || math.IsInf(v, 0); bad != errors.Is(err, ErrValue) {
				t.Errorf("Add(%v) = %v", v, err)
			}
		}
	}
	want(t, s, Summary{30, 2, 3})
}

// Invariant 4.
func TestClose(t *testing.T) {
	before := live()
	s := open(t)
	_ = s.Add(1)
	if n := live() - before; n != 1 {
		t.Errorf("New has made %d objects", n)
	}
	for range 3 {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}
	if n := live() - before; n != 0 {
		t.Errorf("after three calls of Close, the number of objects has changed by %d; want 0", n)
	}
	used := calls()
	_, err := s.Summary()
	if !errors.Is(err, ErrClosed) || !errors.Is(s.Add(1), ErrClosed) || calls() != used {
		t.Errorf("after Close: Summary = %v, Add = %v, %d calls of C; want ErrClosed, ErrClosed, 0", err, s.Add(1), calls()-used)
	}
	for range 1000 { // a full batch must not get through either
		_ = s.Add(1)
	}
	if calls() != used {
		t.Error("Add calls C after Close")
	}
	collect(func() bool { return false }, 20)
	if n := live() - before; n != 0 {
		t.Errorf("after the garbage collector, the number of objects has changed by %d; want 0", n)
	}
}

// collect runs the garbage collector until done returns true, or n times.
func collect(done func() bool, n int) {
	for range n {
		runtime.GC()
		if done() {
			return
		}
		time.Sleep(time.Millisecond) // cleanups have a goroutine of their own
	}
}

// Invariant 5.
func TestForgottenStatsAreFreed(t *testing.T) {
	before := live()
	const n = 50
	func() {
		for range n {
			s, err := New()
			if err != nil {
				t.Fatal(err)
			}
			_ = s.Add(1)
		}
	}()
	collect(func() bool { return live() == before }, 200)
	if left := live() - before; left != 0 {
		t.Errorf("%d of %d forgotten objects are still there", left, n)
	}
	s := open(t) // but not one that is in use
	for i := range 20 {
		_ = s.Add(float64(i))
		runtime.GC()
	}
	want(t, s, Summary{20, 9.5, 19})
}

// Invariant 6.
func TestConcurrentUse(t *testing.T) {
	for range 20 {
		s := open(t)
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for i := range 1000 {
					_ = s.Add(1)
					if i%100 == 0 {
						_, _ = s.Summary()
					}
				}
			})
		}
		wg.Wait()
		want(t, s, Summary{8000, 1, 1})
		for range 4 {
			wg.Go(func() { _ = s.Add(1); _, _ = s.Summary() })
			wg.Go(func() { _ = s.Close() })
		}
		wg.Wait()
	}
}

// BenchmarkAdd shows what the batches are for. BenchmarkCall is the price of a single call.
func BenchmarkAdd(b *testing.B) {
	s := open(b)
	for b.Loop() {
		_ = s.Add(1)
	}
}

func BenchmarkCall(b *testing.B) {
	for b.Loop() {
		calls()
	}
}
