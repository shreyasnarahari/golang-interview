package exercises

import "runtime"

// WithProcs sets GOMAXPROCS to n, calls f, and then restores the previous value,
// even if f panics. The panic itself continues to the caller. n must be at least 1.
//
// GOMAXPROCS belongs to the whole process, so other goroutines notice too.
func WithProcs(n int, f func()) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(n))
	f()
}
