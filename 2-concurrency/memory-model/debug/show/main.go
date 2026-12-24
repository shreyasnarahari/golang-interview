// Command show starts the service many times and asks for a country at once.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	countries "golang-interview/2-concurrency/memory-model/debug"
)

func main() {
	const starts, requests = 200, 8
	var wrong atomic.Int32
	for range starts {
		table := countries.New(func(add func(code, name string)) {
			for _, code := range []string{"BE", "DE", "FR", "IT", "LU"} {
				time.Sleep(20 * time.Microsecond) // the table comes from a file
				add(code, "somewhere else")
			}
			add("NL", "Netherlands")
		})
		var wg sync.WaitGroup
		for range requests {
			wg.Go(func() {
				if name, _ := table.Name("NL"); name != "Netherlands" {
					wrong.Add(1)
				}
			})
		}
		wg.Wait()
	}
	fmt.Printf("%d of %d requests after a start did not know NL\n", wrong.Load(), starts*requests)
}
