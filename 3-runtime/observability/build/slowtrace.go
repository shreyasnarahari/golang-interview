// Package slowtrace answers the question "what happened during that slow request?" It
// lets the runtime record all the time, and saves the last moments when a request was
// slow. It uses runtime/trace.FlightRecorder.
//
//  1. Do calls f once, on the caller's goroutine. A panic in f goes on to the caller.
//  2. If f took at least Threshold, Save gets a trace that covers the end of the
//     request. The trace contains the name of the request, as a message of trace.Log.
//  3. Faster requests are not saved. There is at most one recording per Interval,
//     however many slow requests end at the same time.
//  4. Do does not wait for Save. Calls of Save never overlap.
//  5. Close waits for a Save that is running, and turns off the recording. After that,
//     Do still calls f, and nothing is saved. Close may be called more than once.
package slowtrace

import "time"

// Options configure a Recorder. All fields are required.
type Options struct {
	Threshold time.Duration
	Interval  time.Duration
	Window    time.Duration // how far a trace goes back
	Save      func(name string, trace []byte)
}

// Recorder watches requests.
type Recorder struct{}

// New starts the recording. It fails if another flight recorder is active, because the
// runtime allows only one.
func New(o Options) (*Recorder, error) {
	panic("TODO: implement New")
}

// Do runs one request.
func (r *Recorder) Do(name string, f func()) {
	panic("TODO: implement Do")
}

// Close ends the recording.
func (r *Recorder) Close() {
	panic("TODO: implement Close")
}
