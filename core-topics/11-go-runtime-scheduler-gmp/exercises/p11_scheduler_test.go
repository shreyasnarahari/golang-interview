package exercises

import (
	"runtime"
	"testing"
)

// startFrom sets GOMAXPROCS to a value that is not the default, so that
// restoring the default instead of the previous value does not go unnoticed.
func startFrom(t *testing.T, n int) {
	old := runtime.GOMAXPROCS(n)
	t.Cleanup(func() { runtime.GOMAXPROCS(old) })
}

func TestWithProcs(t *testing.T) {
	outside := runtime.NumCPU() + 3
	startFrom(t, outside)
	for _, n := range []int{1, 2, outside + 1} {
		calls := 0
		WithProcs(n, func() {
			calls++
			if got := runtime.GOMAXPROCS(0); got != n {
				t.Errorf("GOMAXPROCS is %d inside WithProcs(%d)", got, n)
			}
		})
		if calls != 1 {
			t.Errorf("WithProcs(%d) called f %d times; want 1", n, calls)
		}
		if got := runtime.GOMAXPROCS(0); got != outside {
			t.Errorf("GOMAXPROCS is %d after WithProcs(%d); want the previous %d", got, n, outside)
		}
	}
}

func TestWithProcsNested(t *testing.T) {
	startFrom(t, 5)
	WithProcs(3, func() {
		WithProcs(2, func() {})
		if got := runtime.GOMAXPROCS(0); got != 3 {
			t.Errorf("GOMAXPROCS is %d after the inner call; want 3", got)
		}
	})
}

func TestWithProcsRestoresAfterPanic(t *testing.T) {
	startFrom(t, 5)
	func() {
		defer func() {
			if v := recover(); v != "boom" {
				t.Errorf("recovered %v; want the panic from f", v)
			}
		}()
		WithProcs(2, func() { panic("boom") })
	}()
	if got := runtime.GOMAXPROCS(0); got != 5 {
		t.Errorf("GOMAXPROCS is %d after f panicked; want the previous 5", got)
	}
}
