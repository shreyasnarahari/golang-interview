// Command show sends each payment eight times at almost the same moment, like an
// impatient client.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"

	payments "golang-interview/debug/02-double-charge"
)

func main() {
	const trials = 2000
	double := 0
	for range trials {
		var charges atomic.Int32
		s := payments.New(func(amount int) (payments.Receipt, error) {
			n := charges.Add(1)
			return payments.Receipt{ID: fmt.Sprint("ch_", n), Amount: amount}, nil
		})
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() { _, _ = s.Pay("order-1", 100) })
		}
		wg.Wait()
		if charges.Load() > 1 {
			double++
		}
	}
	fmt.Printf("%d of %d orders were charged more than once\n", double, trials)
}
