// Command loadgen sends requests to a store at a fixed rate and reports the latency. It is
// given, and uses the package load that you write in milestone 5.
//
//	loadgen -rate 2000                      one run
//	loadgen -rate 500,1000,2000,4000        a curve
//	loadgen -rate 2000 -count 10 -bench     lines for benchstat
//	loadgen -rate 0                         as fast as the connections can; only the
//	                                        throughput of this one means anything
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang-interview/5-systems/store/harness/client"
	"golang-interview/5-systems/store/m5-performance/load"
)

type options struct {
	addr     string
	conns    int
	pipeline int
	reads    int
	keys     int
	value    string
	duration time.Duration
}

func main() {
	var o options
	flag.StringVar(&o.addr, "addr", "localhost:7379", "`address` of the store")
	flag.IntVar(&o.conns, "conns", 64, "connections")
	flag.IntVar(&o.pipeline, "pipeline", 1, "commands that are sent together, as one request")
	flag.IntVar(&o.reads, "reads", 0, "how many `percent` of the commands are GET; the others are SET")
	flag.IntVar(&o.keys, "keys", 100_000, "different keys")
	flag.DurationVar(&o.duration, "duration", 5*time.Second, "how long one run takes")
	size := flag.Int("size", 100, "`bytes` per value")
	rates := flag.String("rate", "1000", "requests per second; several with commas; 0 means as many as possible")
	count := flag.Int("count", 1, "how often each rate is measured")
	bench := flag.Bool("bench", false, "print the results in the format of go test -bench")
	flag.Parse()
	o.value = strings.Repeat("v", *size)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, o, *rates, *count, *bench); err != nil {
		fmt.Fprintln(os.Stderr, "loadgen:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, o options, rates string, count int, bench bool) error {
	conns := make([]*client.Conn, o.conns)
	for i := range conns {
		c, err := client.Dial(o.addr)
		if err != nil {
			return err
		}
		defer func() { _ = c.Close() }()
		conns[i] = c
	}
	if !bench {
		fmt.Printf("%10s %10s %8s %10s %10s %10s %10s\n", "rate", "commands/s", "failed", "p50", "p99", "p99.9", "max")
	}
	for text := range strings.SplitSeq(rates, ",") {
		rate, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || rate < 0 {
			return fmt.Errorf("%q is not a rate", text)
		}
		for range count {
			do := func(worker int) error { return o.request(conns[worker]) }
			var r load.Report
			if rate == 0 {
				r = flatOut(ctx, o, do)
			} else {
				r = load.Run(ctx, load.Config{Rate: rate, Duration: o.duration, Workers: o.conns}, do)
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			print(rate, o, r, bench)
			if r.Failed == r.Sent {
				return errors.New("all requests have failed")
			}
		}
	}
	return nil
}

// request sends one pipeline and waits for all of its replies.
func (o options) request(c *client.Conn) error {
	for range o.pipeline {
		key := strconv.Itoa(rand.IntN(o.keys))
		if rand.IntN(100) < o.reads {
			c.Send("GET", key)
		} else {
			c.Send("SET", key, o.value)
		}
	}
	if err := c.Flush(); err != nil {
		return err
	}
	var failed error
	for range o.pipeline {
		if _, err := c.Receive(); err != nil && !errors.Is(err, client.ErrNil) {
			failed = err
		}
	}
	return failed
}

// flatOut is a closed loop: every connection sends its next request when the last one is
// answered. That finds the limit. The latencies are useless, so it does not report any.
func flatOut(ctx context.Context, o options, do func(worker int) error) load.Report {
	var rep load.Report
	var mu sync.Mutex
	var wg sync.WaitGroup
	start := time.Now()
	for w := range o.conns {
		wg.Go(func() {
			sent, failed := 0, 0
			for time.Since(start) < o.duration && ctx.Err() == nil {
				if do(w) != nil {
					failed++
				}
				sent++
			}
			mu.Lock()
			defer mu.Unlock()
			rep.Sent += sent
			rep.Failed += failed
		})
	}
	wg.Wait()
	rep.Elapsed = time.Since(start)
	return rep
}

func print(rate int, o options, r load.Report, bench bool) {
	perSecond := float64((r.Sent-r.Failed)*o.pipeline) / r.Elapsed.Seconds()
	switch {
	case bench && rate == 0:
		fmt.Printf("BenchmarkMax/conns=%d/pipeline=%d 1 %.0f commands/s\n", o.conns, o.pipeline, perSecond)
	case bench:
		fmt.Printf("BenchmarkLoad/rate=%d/conns=%d/pipeline=%d 1 %d p50-ns %d p99-ns %.0f commands/s\n",
			rate, o.conns, o.pipeline, r.Percentile(50), r.Percentile(99), perSecond)
	case rate == 0:
		fmt.Printf("%10s %10.0f %8d\n", "max", perSecond, r.Failed)
	default:
		round := func(p float64) time.Duration { return r.Percentile(p).Round(10 * time.Microsecond) }
		fmt.Printf("%10d %10.0f %8d %10v %10v %10v %10v\n", rate, perSecond, r.Failed, round(50), round(99), round(99.9), round(100))
	}
}
