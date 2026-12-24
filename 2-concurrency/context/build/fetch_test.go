package fetch

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errBusy     = errors.New("busy")
	errNotFound = errors.New("not found")
)

func options() Options {
	return Options{
		Parallel:       10,
		Timeout:        24 * time.Hour,
		AttemptTimeout: time.Minute,
		MaxAttempts:    3,
		BaseDelay:      time.Second,
		MaxDelay:       10 * time.Second,
		Retryable:      func(err error) bool { return errors.Is(err, errBusy) },
	}
}

// service is a fake whose answer depends on the name and the number of the attempt.
type service struct {
	answer func(name string, attempt int) (time.Duration, error)

	mu              sync.Mutex
	start           time.Time
	attempts        map[string][]time.Duration // when each attempt began
	running, busyAt int
}

func newService(answer func(name string, attempt int) (time.Duration, error)) *service {
	return &service{answer: answer, start: time.Now(), attempts: make(map[string][]time.Duration)}
}

func (s *service) get(ctx context.Context, name string) (string, error) {
	s.mu.Lock()
	s.attempts[name] = append(s.attempts[name], time.Since(s.start))
	n := len(s.attempts[name])
	s.running++
	s.busyAt = max(s.busyAt, s.running)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running--
		s.mu.Unlock()
	}()
	delay, err := s.answer(name, n)
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return "", fmt.Errorf("get %s: %w", name, ctx.Err())
	}
	if err != nil {
		return "", err
	}
	return "<" + name + ">", nil
}

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("r%02d", i)
	}
	return out
}

func Test1ParallelLimitIsShared(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(string, int) (time.Duration, error) { return time.Second, nil })
		o := options()
		o.Parallel = 3
		f := New(s.get, o)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				if _, err := f.Fetch(t.Context(), names(6)); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if s.busyAt != 3 {
			t.Errorf("up to %d requests at once; want exactly 3", s.busyAt)
		}
		if d := time.Since(s.start); d != 4*time.Second {
			t.Errorf("12 requests of 1s took %v; want 4s", d)
		}
	})
}

func Test1WaitingForARetryFreesThePlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(name string, attempt int) (time.Duration, error) {
			if name == "flaky" && attempt < 30 {
				return 0, errBusy
			}
			return time.Second, nil
		})
		o := options()
		o.Parallel, o.MaxAttempts = 1, 30
		o.BaseDelay, o.MaxDelay = time.Hour, time.Hour
		f := New(s.get, o)
		var wg sync.WaitGroup
		wg.Go(func() { _, _ = f.Fetch(t.Context(), []string{"flaky"}) })
		synctest.Wait()
		wg.Go(func() { _, _ = f.Fetch(t.Context(), []string{"good"}) })
		wg.Wait()
		if at := s.attempts["good"][0]; at != 0 {
			t.Errorf("a good request had to wait %v for one that was only pausing", at)
		}
	})
}

func Test2CancellationStopsEverything(t *testing.T) {
	for name, tt := range map[string]struct {
		change func(*Options)
		answer func(string, int) (time.Duration, error)
	}{
		"requests": {func(*Options) {}, func(string, int) (time.Duration, error) { return 30 * time.Second, nil }},
		"places":   {func(o *Options) { o.Parallel = 1 }, func(string, int) (time.Duration, error) { return 30 * time.Second, nil }},
		"pauses": {func(o *Options) { o.MaxAttempts, o.BaseDelay, o.MaxDelay = 1000, 10*time.Hour, 10*time.Hour },
			func(string, int) (time.Duration, error) { return 0, errBusy }},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o := options()
				tt.change(&o)
				s := newService(tt.answer)
				gone := errors.New("client went away")
				ctx, cancel := context.WithCancelCause(t.Context())
				time.AfterFunc(5*time.Second, func() { cancel(gone) })
				_, err := New(s.get, o).Fetch(ctx, names(5))
				if !errors.Is(err, gone) {
					t.Errorf("error = %v; want the caller's cause %v", err, gone)
				}
				if d := time.Since(s.start); d != 5*time.Second {
					t.Errorf("returned after %v; want 5s", d)
				}
			})
		})
	}
}

func Test3WhatIsRepeated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(name string, _ int) (time.Duration, error) {
			switch name {
			case "missing":
				return 0, errNotFound
			case "busy":
				return 0, errBusy
			}
			return time.Hour, nil // longer than AttemptTimeout
		})
		f := New(s.get, options())
		for name, want := range map[string]struct {
			attempts int
			err      error
		}{
			"missing": {1, errNotFound},
			"busy":    {3, errBusy},
			"slow":    {3, ErrAttemptTimeout},
		} {
			_, err := f.Fetch(t.Context(), []string{name})
			if n := len(s.attempts[name]); n != want.attempts || !errors.Is(err, want.err) {
				t.Errorf("%s: %d attempts, %v; want %d, %v", name, n, err, want.attempts, want.err)
			}
		}
	})
}

func Test4PausesGrowUpToTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(string, int) (time.Duration, error) { return 0, errBusy })
		o := options()
		o.MaxAttempts = 100 // 1s<<99 does not fit into 64 bits
		if _, err := New(s.get, o).Fetch(t.Context(), []string{"x"}); !errors.Is(err, errBusy) {
			t.Fatalf("error = %v; want %v", err, errBusy)
		}
		at := s.attempts["x"]
		var total time.Duration
		for k := 1; k < len(at); k++ {
			limit := o.MaxDelay
			if k <= 4 { // 1s, 2s, 4s, 8s
				limit = o.BaseDelay << (k - 1)
			}
			pause := at[k] - at[k-1]
			if pause < 0 || pause > limit {
				t.Errorf("pause %d was %v; want 0 to %v", k, pause, limit)
			}
			total += pause
		}
		// 99 pauses, most of them up to 10s. The mean is 5s.
		if mean := total / 99; mean < 3*time.Second || mean > 7*time.Second {
			t.Errorf("the mean pause was %v; want about 5s", mean)
		}
	})
}

func Test4PausesAreRandom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(_ string, attempt int) (time.Duration, error) {
			if attempt == 1 {
				return 0, errBusy
			}
			return 0, nil
		})
		if _, err := New(s.get, options()).Fetch(t.Context(), names(10)); err != nil {
			t.Fatal(err)
		}
		second := make(map[time.Duration]bool)
		for _, at := range s.attempts {
			second[at[1]] = true
		}
		if len(second) < 5 {
			t.Errorf("10 clients that failed together came back at only %d different times", len(second))
		}
	})
}

func Test5OverallDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(string, int) (time.Duration, error) { return 30 * time.Second, nil })
		o := options()
		o.Timeout = 10 * time.Second
		_, err := New(s.get, o).Fetch(t.Context(), names(2))
		if !errors.Is(err, ErrDeadline) || errors.Is(err, ErrAttemptTimeout) {
			t.Errorf("error = %v; want ErrDeadline", err)
		}
		if d := time.Since(s.start); d != 10*time.Second {
			t.Errorf("returned after %v; want 10s", d)
		}
	})
}

func Test6OrderAndIndependence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// r00 is too slow once. The others need almost all of their time.
		s := newService(func(name string, attempt int) (time.Duration, error) {
			if name == "r00" && attempt == 1 {
				return time.Hour, nil
			}
			return 59 * time.Second, nil
		})
		o := options()
		f := New(s.get, o)
		var wg sync.WaitGroup
		wg.Go(func() {
			got, err := f.Fetch(t.Context(), names(5))
			if want := []string{"<r00>", "<r01>", "<r02>", "<r03>", "<r04>"}; err != nil || !slices.Equal(got, want) {
				t.Errorf("Fetch = %q, %v; want %q", got, err, want)
			}
		})
		time.Sleep(30 * time.Second) // r10 is halfway when r00 times out
		wg.Go(func() {
			if _, err := f.Fetch(t.Context(), []string{"r10"}); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
		for name, at := range s.attempts {
			if want := map[bool]int{true: 2, false: 1}[name == "r00"]; len(at) != want {
				t.Errorf("%s: %d attempts; want %d", name, len(at), want)
			}
		}
	})
}

func Test6AFailureStopsTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(func(name string, _ int) (time.Duration, error) {
			if name == "r03" {
				return time.Second, errNotFound
			}
			return 50 * time.Second, nil
		})
		_, err := New(s.get, options()).Fetch(t.Context(), names(5))
		if !errors.Is(err, errNotFound) || !strings.Contains(err.Error(), "r03") {
			t.Errorf("error = %v; want one that names r03 and matches %v", err, errNotFound)
		}
		if d := time.Since(s.start); d != time.Second {
			t.Errorf("returned after %v; want 1s", d)
		}
	})
}
