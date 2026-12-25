// Package stats is the reference solution.
package stats

// #include "lib.h"
import "C"

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"
	"unsafe"
)

// BatchSize is how many values are handed over with one call.
const BatchSize = 256

var (
	// ErrClosed says that the Stats was closed before.
	ErrClosed = errors.New("stats: closed")
	// ErrValue says that a value is infinite or not a number.
	ErrValue = errors.New("stats: value is not finite")
)

// Stats collects numbers.
type Stats struct {
	mu      sync.Mutex // the C library knows nothing about threads
	c       *C.stats   // nil after Close
	batch   []float64  // not handed over yet; all of them are finite
	cleanup runtime.Cleanup
}

// Summary is the result.
type Summary struct {
	Count     int
	Mean, Max float64 // 0 without values
}

// New returns a new Stats. The caller should close it.
func New() (*Stats, error) {
	c, err := C.stats_new() // the second result is errno
	if c == nil {
		return nil, fmt.Errorf("stats: %w", err)
	}
	s := &Stats{c: c, batch: make([]float64, 0, BatchSize)}
	// The safety net. It gets c and not s, because it runs when s is gone.
	s.cleanup = runtime.AddCleanup(s, func(c *C.stats) { C.stats_free(c) }, c)
	return s, nil
}

// Add adds a value.
func (s *Stats) Add(v float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		return ErrClosed
	}
	if math.IsInf(v, 0) || math.IsNaN(v) { // C would find it too late to tell who it was
		return ErrValue
	}
	if s.batch = append(s.batch, v); len(s.batch) == BatchSize {
		return s.flushLocked()
	}
	return nil
}

// flushLocked hands the batch over.
func (s *Stats) flushLocked() error {
	if len(s.batch) == 0 {
		return nil
	}
	n := C.stats_add_many(s.c, (*C.double)(unsafe.SliceData(s.batch)), C.size_t(len(s.batch)))
	// The deferred Unlock of the caller uses s after this call, so the cleanup cannot run
	// during it. Without such a use, there would have to be a runtime.KeepAlive(s) here.
	want := len(s.batch)
	s.batch = s.batch[:0]
	if int(n) != want {
		return fmt.Errorf("stats: only %d of %d values were added", n, want)
	}
	return nil
}

// Summary returns the results for all values so far.
func (s *Stats) Summary() (Summary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		return Summary{}, ErrClosed
	}
	if err := s.flushLocked(); err != nil {
		return Summary{}, err
	}
	return Summary{int(C.stats_count(s.c)), float64(C.stats_mean(s.c)), float64(C.stats_max(s.c))}, nil
}

// Close frees the C object.
func (s *Stats) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		return nil
	}
	s.cleanup.Stop() // or it would be freed twice
	C.stats_free(s.c)
	s.c = nil
	return nil
}

// calls and live are for the tests, which cannot use cgo themselves.
func calls() int { return int(C.stats_calls()) }
func live() int  { return int(C.stats_live()) }
