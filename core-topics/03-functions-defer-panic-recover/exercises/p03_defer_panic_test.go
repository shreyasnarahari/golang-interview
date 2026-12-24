package exercises

import (
	"errors"
	"io"
	"runtime"
	"testing"
)

func TestSafeExecuteWithoutPanic(t *testing.T) {
	calls := 0
	if err := SafeExecute(func() { calls++ }); err != nil {
		t.Errorf("SafeExecute = %v; want nil when fn does not panic", err)
	}
	if calls != 1 {
		t.Errorf("fn was called %d times; want 1", calls)
	}
}

func TestSafeExecuteRecovers(t *testing.T) {
	err := SafeExecute(func() { panic("boom") })
	if err == nil || err.Error() != "recovered panic: boom" {
		t.Errorf(`SafeExecute = %v; want "recovered panic: boom"`, err)
	}
	err = SafeExecute(func() { panic(42) })
	if err == nil || err.Error() != "recovered panic: 42" {
		t.Errorf(`SafeExecute = %v; want "recovered panic: 42"`, err)
	}
}

func TestSafeExecuteWrapsErrors(t *testing.T) {
	err := SafeExecute(func() { panic(io.EOF) })
	if !errors.Is(err, io.EOF) {
		t.Errorf("SafeExecute = %v; want an error that wraps io.EOF", err)
	}
	if err == nil || err.Error() != "recovered panic: EOF" {
		t.Errorf(`SafeExecute = %v; want "recovered panic: EOF"`, err)
	}

	// Run-time panics are errors too.
	var m map[string]int
	err = SafeExecute(func() { m["k"] = 1 })
	if _, ok := errors.AsType[runtime.Error](err); !ok {
		t.Errorf("SafeExecute = %v; want an error that wraps a runtime.Error", err)
	}
}

func TestSafeExecutePanicNil(t *testing.T) {
	err := SafeExecute(func() { panic(nil) })
	if _, ok := errors.AsType[*runtime.PanicNilError](err); !ok {
		t.Errorf("SafeExecute = %v; want an error that wraps *runtime.PanicNilError", err)
	}
}

func TestIncrementWithDefer(t *testing.T) {
	for val, want := range map[int]int{5: 20, 0: 10, -5: 0, 100: 210} {
		if got := IncrementWithDefer(val); got != want {
			t.Errorf("IncrementWithDefer(%d) = %d; want %d", val, got, want)
		}
	}
}
