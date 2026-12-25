// Package stats wraps a small C library, see lib.h. Each call from Go to C costs about as much
// as adding fifty numbers, so the wrapper collects values and hands them over in batches.
//
//  1. The results are the same as if each value had been handed over at once.
//  2. n calls of Add need at most n/BatchSize+1 calls of C.
//  3. A value that is not finite is refused by Add, with ErrValue, and changes nothing.
//  4. After Close, the C object is freed, exactly once, however often Close is called. All
//     other methods return ErrClosed then, and do not call C.
//  5. If somebody forgets Close, the object is freed some time after the Stats has become
//     unreachable, but never while a method runs.
//  6. All methods may be called at the same time.
package stats

// #include "lib.h"
import "C"

import "errors"

// BatchSize is how many values are handed over with one call.
const BatchSize = 256

var (
	// ErrClosed says that the Stats was closed before.
	ErrClosed = errors.New("stats: closed")
	// ErrValue says that a value is infinite or not a number.
	ErrValue = errors.New("stats: value is not finite")
)

// Stats collects numbers.
type Stats struct{}

// Summary is the result.
type Summary struct {
	Count     int
	Mean, Max float64 // 0 without values
}

// New returns a new Stats. The caller should close it.
func New() (*Stats, error) {
	panic("TODO: implement New")
}

// Add adds a value.
func (s *Stats) Add(v float64) error {
	panic("TODO: implement Add")
}

// Summary returns the results for all values so far.
func (s *Stats) Summary() (Summary, error) {
	panic("TODO: implement Summary")
}

// Close frees the C object.
func (s *Stats) Close() error {
	panic("TODO: implement Close")
}

// calls and live are for the tests, which cannot use cgo themselves.
func calls() int { return int(C.stats_calls()) }
func live() int  { return int(C.stats_live()) }
