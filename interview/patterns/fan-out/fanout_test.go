package fanout

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func after(d time.Duration, hits ...string) Backend {
	return func(ctx context.Context, q string) ([]string, error) {
		select {
		case <-time.After(d):
			return append([]string{q}, hits...), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func TestResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		broken := errors.New("broken")
		tired := errors.New("tired")
		ctx, cancel := context.WithTimeoutCause(t.Context(), time.Second, tired)
		defer cancel()
		begin := time.Now()
		got := Search(ctx, "q", map[string]Backend{
			"d-slow": after(time.Hour), "a-fast": after(time.Millisecond, "x"), "c-late": after(900*time.Millisecond, "y"),
			"b-broken": func(context.Context, string) ([]string, error) { return nil, broken },
			"e-panics": func(context.Context, string) ([]string, error) { panic("on fire") },
		}, 10)
		if took := time.Since(begin); took != time.Second {
			t.Errorf("Search took %v; want the 1s of its context", took)
		}
		if len(got) != 5 {
			t.Fatalf("%d results; want 5", len(got))
		}
		for i, want := range []struct {
			name, hits string
			err        error
		}{{"a-fast", "[q x]", nil}, {"b-broken", "[]", broken}, {"c-late", "[q y]", nil}, {"d-slow", "[]", tired}} {
			if g := got[i]; g.Backend != want.name || fmt.Sprint(g.Hits) != want.hits || !errors.Is(g.Err, want.err) {
				t.Errorf("result %d is %+v; want %+v", i, g, want)
			}
		}
		if g := got[4]; g.Backend != "e-panics" || g.Err == nil || !strings.Contains(g.Err.Error(), "on fire") {
			t.Errorf("the backend that panics has %+v", g)
		}
	})
}

func TestLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var now, most, asked atomic.Int64
		backends := make(map[string]Backend)
		for i := range 20 {
			backends[fmt.Sprintf("%02d", i)] = func(ctx context.Context, q string) ([]string, error) {
				asked.Add(1)
				most.Store(max(most.Load(), now.Add(1)))
				defer now.Add(-1)
				return after(time.Second)(ctx, q)
			}
		}
		begin := time.Now()
		for _, r := range Search(t.Context(), "q", backends, 5) {
			if r.Err != nil {
				t.Errorf("%s: %v", r.Backend, r.Err)
			}
		}
		if took := time.Since(begin); most.Load() != 5 || took != 4*time.Second {
			t.Errorf("up to %d at once, for %v; want 5, for 4s", most.Load(), took)
		}
		// Those that still wait for their turn when the time is up are never asked.
		asked.Store(0)
		ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
		defer cancel()
		begin = time.Now()
		failed := 0
		for _, r := range Search(ctx, "q", backends, 5) {
			if errors.Is(r.Err, context.DeadlineExceeded) {
				failed++
			}
		}
		if took := time.Since(begin); failed != 15 || took != 1500*time.Millisecond || asked.Load() != 10 {
			t.Errorf("%d backends were asked, and %d failed after %v; want 10 and 15 after 1.5s", asked.Load(), failed, took)
		}
	})
}

func TestNothing(t *testing.T) {
	if got := Search(t.Context(), "q", nil, 3); len(got) != 0 {
		t.Errorf("Search without backends = %v", got)
	}
}
