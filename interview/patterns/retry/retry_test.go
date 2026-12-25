package retry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errBusy = errors.New("busy")
	policy  = Policy{Attempts: 5, Base: 100 * time.Millisecond, Max: 300 * time.Millisecond}
)

// record runs Do in virtual time, with an f that has these results, and then succeeds.
func record(ctx context.Context, p Policy, results ...error) (pauses []time.Duration, err error) {
	var last time.Time
	n := 0
	err = Do(ctx, p, func(context.Context) error {
		if n > 0 {
			pauses = append(pauses, time.Since(last))
		}
		last = time.Now()
		if n++; n <= len(results) {
			return results[n-1]
		}
		return nil
	})
	return pauses, err
}

func TestPausesAreRandom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const runs = 2000
		limits := []time.Duration{100, 200, 300, 300} // in ms; Max comes after the second one
		sums := make([]time.Duration, len(limits))
		low := make([]int, len(limits)) // in the first tenth
		for range runs {
			pauses, err := record(t.Context(), policy, errBusy, errBusy, errBusy, errBusy)
			if err != nil || len(pauses) != 4 {
				t.Fatalf("%d pauses, %v; want 4, and a success with the fifth attempt", len(pauses), err)
			}
			for i, d := range pauses {
				limit := limits[i] * time.Millisecond
				if d < 0 || d > limit {
					t.Fatalf("pause %d lasted %v; want up to %v", i+1, d, limit)
				}
				if d < limit/10 {
					low[i]++
				}
				sums[i] += d
			}
		}
		for i, sum := range sums {
			half := limits[i] * time.Millisecond / 2
			if mean := sum / runs; mean < half*9/10 || mean > half*11/10 || low[i] < runs/20 || low[i] > runs/5 {
				t.Errorf("pause %d: the mean is %v, and %d of %d are in the first tenth; want %v, and about %d", i+1, mean, low[i], runs, half, runs/10)
			}
		}
	})
}

func TestTheEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		if pauses, err := record(t.Context(), policy); len(pauses) != 0 || err != nil || time.Since(begin) != 0 {
			t.Errorf("a success at once: %v, %v", pauses, err)
		}
		pauses, err := record(t.Context(), policy, errBusy, errBusy, errBusy, errBusy, errBusy, errBusy)
		if len(pauses) != 4 || !errors.Is(err, ErrGaveUp) || !errors.Is(err, errBusy) {
			t.Errorf("after 5 failures: %d pauses, %v; want 4, and an error with ErrGaveUp and the last one", len(pauses), err)
		}
		var total time.Duration
		for _, d := range pauses {
			total += d
		}
		if took := time.Since(begin); took != total {
			t.Errorf("Do waited %v after the last attempt", took-total)
		}
		if pauses, err := record(t.Context(), policy, errBusy, Permanent(errBusy)); len(pauses) != 1 || err != errBusy {
			t.Errorf("a permanent error: %d pauses, %v; want 1, and the error itself", len(pauses), err)
		}
		if Permanent(nil) != nil || After(nil, time.Second) != nil {
			t.Error("a success has become an error")
		}
	})
}

func TestServerSaysWhen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 50 {
			pauses, err := record(t.Context(), policy, After(errBusy, 10*time.Second), errBusy)
			if err != nil || pauses[0] < 10*time.Second || pauses[0] > 10*time.Second+100*time.Millisecond || pauses[1] > 200*time.Millisecond {
				t.Fatalf("pauses %v, %v; want 10s or a little more, and then up to 200ms", pauses, err)
			}
		}
		err := Do(t.Context(), Policy{1, 1, 1}, func(context.Context) error { return After(errBusy, time.Second) })
		if !errors.Is(err, errBusy) {
			t.Errorf("Do = %v; want the error in After", err)
		}
	})
}

func TestContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := Policy{Attempts: 1000, Base: time.Hour, Max: time.Hour}
		tired := errors.New("tired")
		ctx, cancel := context.WithCancelCause(t.Context())
		time.AfterFunc(time.Millisecond, func() { cancel(tired) })
		begin := time.Now()
		_, err := record(ctx, slow, errBusy, errBusy, errBusy, errBusy, errBusy, errBusy)
		if !errors.Is(err, tired) || !errors.Is(err, errBusy) || time.Since(begin) != time.Millisecond {
			t.Errorf("cancelled during a pause: %v after %v; want the cause and the last error, after 1ms", err, time.Since(begin))
		}
		calls := 0
		if err := Do(ctx, policy, func(context.Context) error { calls++; return nil }); calls != 0 || !errors.Is(err, tired) {
			t.Errorf("cancelled before: %d calls, %v; want none, and the cause", calls, err)
		}
		// 20s are left, and the server says 30s.
		ctx2, cancel2 := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel2()
		begin = time.Now()
		_, err = record(ctx2, policy, After(errBusy, 30*time.Second))
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, errBusy) || time.Since(begin) != 0 {
			t.Errorf("no time for the pause: %v after %v; want DeadlineExceeded and the last error, at once", err, time.Since(begin))
		}
	})
}

func TestNoOverflow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		_ = Do(t.Context(), Policy{Attempts: 200, Base: time.Second, Max: time.Minute}, func(context.Context) error { n++; return errBusy })
		if n != 200 {
			t.Errorf("%d attempts; want 200", n)
		}
	})
}
