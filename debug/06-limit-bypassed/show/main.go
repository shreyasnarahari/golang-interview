// Command show is a client with a limit of 5 requests per minute that sends short
// bursts. The service forgets idle clients in the background, with settings that are
// a thousand times shorter than the real ones.
package main

import (
	"fmt"
	"time"

	limiter "golang-interview/debug/06-limit-bypassed"
)

func main() {
	l := limiter.New(5, time.Minute)
	go func() {
		for range time.Tick(time.Millisecond) {
			l.EvictIdle(2 * time.Millisecond)
		}
	}()
	start := time.Now()
	allowed := 0
	for range 10 {
		for range 5 {
			if l.Allow("client") {
				allowed++
			}
		}
		time.Sleep(6 * time.Millisecond)
	}
	fmt.Printf("%d requests allowed in %v; the limit is 5 per minute\n", allowed, time.Since(start).Round(time.Millisecond))
}
