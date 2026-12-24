package exercises

// ParallelSum returns the sum of f(n) for every n in nums. It calls f from up to
// workers goroutines at once, and never from more. No worker may sit idle while
// there are numbers left. If workers is less than 1, it uses one.
func ParallelSum(nums []int, workers int, f func(int) int) int {
	panic("TODO: implement ParallelSum")
}

// NonBlockingReceive receives a value from ch if one is ready. It never waits.
// The result is 0, false if no value is ready, or if ch is closed and empty, or
// if ch is nil.
func NonBlockingReceive(ch <-chan int) (int, bool) {
	panic("TODO: implement NonBlockingReceive")
}
