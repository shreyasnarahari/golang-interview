// Package load is the reference solution of the load generator of milestone 5.
package load

import (
	"context"
	"math"
	"slices"
	"sync"
	"sync/atomic"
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
	total := int64(float64(cfg.Rate) * cfg.Duration.Seconds())
	start := time.Now()
	var next atomic.Int64 // the timetable: whoever is free takes the next request
	var mu sync.Mutex
	var rep Report
	var wg sync.WaitGroup
	for w := range cfg.Workers {
		wg.Go(func() {
			var mine []time.Duration
			sent := 0
			for {
				i := next.Add(1) - 1
				if i >= total {
					break
				}
				due := start.Add(time.Duration(float64(i) / float64(cfg.Rate) * float64(time.Second)))
				if !sleepUntil(ctx, due) {
					break
				}
				err := do(w)
				sent++
				if err == nil {
					mine = append(mine, time.Since(due))
				}
			}
			mu.Lock()
			defer mu.Unlock()
			rep.Sent += sent
			rep.Failed += sent - len(mine)
			rep.Latencies = append(rep.Latencies, mine...)
		})
	}
	wg.Wait()
	rep.Elapsed = time.Since(start)
	slices.Sort(rep.Latencies)
	return rep
}

// sleepUntil returns false if ctx ends before.
func sleepUntil(ctx context.Context, t time.Time) bool {
	if d := time.Until(t); d > 0 {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
	}
	return ctx.Err() == nil
}

// Percentile returns the smallest latency that at least p percent of the requests did not
// exceed. It returns 0 if there are no latencies.
func (r Report) Percentile(p float64) time.Duration {
	if len(r.Latencies) == 0 {
		return 0
	}
	// 99.9 percent of 1000 is 999, but not for a float64. Without the small correction, it
	// would be the slowest one.
	rank := int(math.Ceil(p/100*float64(len(r.Latencies)) - 1e-6))
	return r.Latencies[min(max(rank, 1), len(r.Latencies))-1]
}
