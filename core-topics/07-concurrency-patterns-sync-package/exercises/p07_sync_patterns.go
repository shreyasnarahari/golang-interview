package exercises

import (
	"sync"
)

// SafeCounter wraps an integer counter with an RWMutex. Its zero value is ready
// to use, and its methods may be called from several goroutines at once.
type SafeCounter struct {
	mu  sync.RWMutex
	val int
}

// Inc adds 1.
func (c *SafeCounter) Inc() {
	panic("TODO: implement Inc")
}

// Value returns the number of calls to Inc so far.
func (c *SafeCounter) Value() int {
	panic("TODO: implement Value")
}

// WorkerPool returns workerFn(j) for every job j, in any order. It calls
// workerFn from up to numWorkers goroutines at once, and never from more. No
// worker may sit idle while there are jobs left. If numWorkers is less than 1,
// it uses one, because a pool without workers would lose every job.
func WorkerPool(numWorkers int, jobs []int, workerFn func(int) int) []int {
	panic("TODO: implement WorkerPool")
}
