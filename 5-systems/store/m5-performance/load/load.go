// Package load sends requests at a fixed rate and measures how long they take. It is a part
// of milestone 5 of the store.
//
//  1. Request i is due i/rate seconds after the start, whatever happens to the others.
//     Nothing is left out because the system under test is slow.
//  2. The latency of a request is the time from the moment at which it was due until its
//     end. If it had to wait for a free worker, that time counts.
//  3. A request that fails is counted, and does not stop the others.
//
// Users do not wait until everybody else has been served before they come. A generator that
// sends the next request after the reply to the one before does: when the system stops for
// a second, it stops too, and notes one slow request instead of a thousand.
package load

import (
	"context"
	"time"
)

// Config says what to send.
type Config struct {
	Rate     int           // requests per second
	Duration time.Duration // Rate * Duration requests are sent
	Workers  int           // how many requests can be in progress at once
}

// Report is the result of a run.
type Report struct {
	Sent    int           // requests that have ended, with or without an error
	Failed  int           // those with an error
	Elapsed time.Duration // from the start to the end of the last request
	// Latencies has the latency of every request without an error, in ascending order.
	Latencies []time.Duration
}

// Run calls do for each request. worker is the number of the worker, from 0 to
// cfg.Workers-1. The calls for one worker never overlap, so each can have a connection.
//
// If ctx ends, no more requests are sent, and Run returns when those in progress have
// ended.
func Run(ctx context.Context, cfg Config, do func(worker int) error) Report {
	panic("TODO: implement Run")
}

// Percentile returns the smallest latency that at least p percent of the requests did not
// exceed. It returns 0 if there are no latencies.
func (r Report) Percentile(p float64) time.Duration {
	panic("TODO: implement Percentile")
}
