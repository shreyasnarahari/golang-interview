package exercises

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// These tests run in synctest bubbles, where the clock is virtual. They check
// the exact moment at which the fetch returns, and they never really wait.

func TestFetchSucceeds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		start := time.Now()
		data, err := FetchDataWithTimeout(ctx, time.Second)
		if err != nil || data != "success data" {
			t.Errorf("got %q, %v; want success data", data, err)
		}
		if got := time.Since(start); got != time.Second {
			t.Errorf("returned after %v; want exactly the latency of 1s", got)
		}
	})
}

func TestFetchStopsAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancel()
		start := time.Now()
		data, err := FetchDataWithTimeout(ctx, time.Hour)
		if got := time.Since(start); got != 10*time.Millisecond {
			t.Errorf("returned after %v; want exactly 10ms", got)
		}
		if data != "" || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %q, %v; want context.DeadlineExceeded", data, err)
		}
	})
}

func TestFetchStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(5*time.Millisecond, cancel)
		start := time.Now()
		_, err := FetchDataWithTimeout(ctx, time.Hour)
		if got := time.Since(start); got != 5*time.Millisecond {
			t.Errorf("returned after %v; want exactly 5ms", got)
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v; want context.Canceled", err)
		}
	})
}

func TestContextValue(t *testing.T) {
	ctx := WithUserContext(t.Context(), "user_99")
	if user, err := GetUserFromContext(ctx); err != nil || user != "user_99" {
		t.Errorf("got %q, %v; want user_99", user, err)
	}
	// The innermost value wins, and the outer context is not changed.
	inner := WithUserContext(ctx, "user_1")
	if user, err := GetUserFromContext(inner); err != nil || user != "user_1" {
		t.Errorf("inner context: got %q, %v; want user_1", user, err)
	}
	if user, err := GetUserFromContext(ctx); err != nil || user != "user_99" {
		t.Errorf("outer context: got %q, %v; want user_99", user, err)
	}
}

func TestContextValueMissing(t *testing.T) {
	if user, err := GetUserFromContext(t.Context()); err == nil {
		t.Errorf("got %q and no error from a context without a user", user)
	}
}

func TestContextKeyDoesNotCollide(t *testing.T) {
	// Another package might use the plain string "user_id" as its key.
	theirs := context.WithValue(t.Context(), "user_id", "intruder") //nolint:staticcheck // SA1029: that mistake is the subject
	if user, err := GetUserFromContext(theirs); err == nil {
		t.Errorf("read %q, which another package stored", user)
	}
	ours := WithUserContext(t.Context(), "user_99")
	if v := ours.Value("user_id"); v != nil {
		t.Errorf("another package can read %v by using a plain string key", v)
	}
}
