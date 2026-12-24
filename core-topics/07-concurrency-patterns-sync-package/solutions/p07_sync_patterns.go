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
	c.mu.Lock()
	defer c.mu.Unlock()
	c.val++
}

// Value returns the number of calls to Inc so far.
func (c *SafeCounter) Value() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.val
}

// WorkerPool returns workerFn(j) for every job j, in any order. It calls
// workerFn from up to numWorkers goroutines at once, and never from more. No
// worker may sit idle while there are jobs left. If numWorkers is less than 1,
// it uses one, because a pool without workers would lose every job.
func WorkerPool(numWorkers int, jobs []int, workerFn func(int) int) []int {
	jobCh := make(chan int, len(jobs))
	resCh := make(chan int, len(jobs))
	var wg sync.WaitGroup

	for range max(numWorkers, 1) {
		wg.Go(func() {
			for j := range jobCh {
				resCh <- workerFn(j)
			}
		})
	}

	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	wg.Wait()
	close(resCh)

	var results []int
	for res := range resCh {
		results = append(results, res)
	}
	return results
}
