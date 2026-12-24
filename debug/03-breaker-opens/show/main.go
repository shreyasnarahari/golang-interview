// Command show uses a breaker that should open after 3 failures in a row.
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	breaker "golang-interview/debug/03-breaker-opens"
)

func main() {
	b := breaker.New(3, 50*time.Millisecond)
	ok := func() error { return nil }
	fail := func() error { return errors.New("timeout") }

	calls := 0
	for range 3 { // one failure, then a quiet day
		_ = b.Do(fail)
		for range 100_000 {
			calls++
			if err := b.Do(ok); err != nil {
				fmt.Printf("after %d calls that all worked: %v\n", calls-1, err)
				break
			}
		}
	}

	time.Sleep(60 * time.Millisecond) // the pause is over
	var arrived atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			_ = b.Do(func() error {
				arrived.Add(1)
				time.Sleep(10 * time.Millisecond)
				return errors.New("still down")
			})
		})
	}
	wg.Wait()
	fmt.Printf("after the pause, %d of 50 calls reached the service\n", arrived.Load())
}
