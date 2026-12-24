package exercises

// ParallelSum returns the sum of f(n) for every n in nums. It calls f from up to
// workers goroutines at once, and never from more. No worker may sit idle while
// there are numbers left. If workers is less than 1, it uses one.
func ParallelSum(nums []int, workers int, f func(int) int) int {
	workers = max(workers, 1)
	work := make(chan int)
	sums := make(chan int)
	for range workers {
		go func() {
			sum := 0
			for n := range work {
				sum += f(n)
			}
			sums <- sum
		}()
	}
	for _, n := range nums {
		work <- n // whichever worker is free takes it
	}
	close(work)

	// Receiving one sum per worker also means that every worker is done.
	total := 0
	for range workers {
		total += <-sums
	}
	return total
}

// NonBlockingReceive receives a value from ch if one is ready. It never waits.
// The result is 0, false if no value is ready, or if ch is closed and empty, or
// if ch is nil.
func NonBlockingReceive(ch <-chan int) (int, bool) {
	select {
	case val, ok := <-ch:
		return val, ok
	default:
		return 0, false
	}
}
