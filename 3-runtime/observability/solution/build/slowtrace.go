// Package slowtrace is the reference solution.
package slowtrace

import (
	"bytes"
	"context"
	"runtime/trace"
	"sync"
	"time"
)

// Options configure a Recorder. All fields are required.
type Options struct {
	Threshold time.Duration
	Interval  time.Duration
	Window    time.Duration // how far a trace goes back
	Save      func(name string, trace []byte)
}

// Recorder watches requests.
type Recorder struct {
	o      Options
	flight *trace.FlightRecorder

	// mu makes "may I record?" and "I am recording" one step.
	mu     sync.Mutex
	last   time.Time // when the last recording began
	busy   bool      // a Save is running
	closed bool
	saving sync.WaitGroup
}

// New starts the recording.
func New(o Options) (*Recorder, error) {
	r := &Recorder{o: o, flight: trace.NewFlightRecorder(trace.FlightRecorderConfig{MinAge: o.Window})}
	if err := r.flight.Start(); err != nil {
		return nil, err
	}
	return r, nil
}

// Do runs one request.
func (r *Recorder) Do(name string, f func()) {
	start := time.Now()
	defer func() { // also after a panic, which goes on by itself
		if time.Since(start) >= r.o.Threshold {
			r.record(name)
		}
	}()
	f()
}

// record starts a recording, unless it is too early for one.
func (r *Recorder) record(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if r.closed || r.busy || !r.last.IsZero() && now.Sub(r.last) < r.o.Interval {
		return
	}
	r.last, r.busy = now, true
	trace.Log(context.Background(), "slow request", name) // marks the place in the trace
	r.saving.Go(func() {
		defer func() {
			r.mu.Lock()
			r.busy = false
			r.mu.Unlock()
		}()
		var buf bytes.Buffer
		if _, err := r.flight.WriteTo(&buf); err != nil {
			return // nothing to save; the request itself was not affected
		}
		r.o.Save(name, buf.Bytes())
	})
}

// Close ends the recording.
func (r *Recorder) Close() {
	r.mu.Lock()
	r.closed = true // so that nothing is added to saving from here on
	r.mu.Unlock()
	r.saving.Wait()
	r.flight.Stop()
}
