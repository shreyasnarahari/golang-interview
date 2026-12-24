// Command show submits jobs of which most fail, as fast as the pool takes them.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"sync/atomic"
	"time"

	jobqueue "golang-interview/debug/01-job-queue-stops"
)

func main() {
	const jobs = 10_000
	p := jobqueue.New(4)
	var submitted atomic.Int64
	go func() {
		for i := range jobs {
			_ = p.Submit(context.Background(), func() error {
				time.Sleep(10 * time.Microsecond)
				if i%5 == 0 {
					return nil
				}
				return errors.New("the service is down")
			})
			submitted.Add(1)
		}
	}()
	for last := int64(-1); ; time.Sleep(time.Second) {
		now := submitted.Load()
		fmt.Printf("%d of %d jobs submitted\n", now, jobs)
		if now == jobs {
			return
		}
		if now == last {
			fmt.Println("no progress for a second; these are the goroutines:")
			_ = pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
			os.Exit(1)
		}
		last = now
	}
}
