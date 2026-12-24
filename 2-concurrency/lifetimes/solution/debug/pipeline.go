// Package pipeline is the repaired version.
package pipeline

import (
	"context"
	"fmt"
	"sync"
)

type parsed struct {
	line int
	val  int
	err  error
}

// Sum parses the lines with several workers and returns the sum.
func Sum(ctx context.Context, lines []string, workers int, parse func(string) (int, error)) (int, error) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait() // runs second: every goroutine has ended when Sum returns
	defer cancel()  // runs first: tells them to end

	todo := make(chan int)
	wg.Go(func() {
		defer close(todo)
		for i := range lines {
			select {
			case todo <- i:
			case <-ctx.Done():
				return
			}
		}
	})

	results := make(chan parsed)
	for range workers {
		wg.Go(func() {
			for i := range todo {
				val, err := parse(lines[i])
				select {
				case results <- parsed{i, val, err}:
				case <-ctx.Done():
					return
				}
			}
		})
	}

	sum := 0
	for range lines {
		select {
		case r := <-results:
			if r.err != nil {
				return 0, fmt.Errorf("line %d: %w", r.line+1, r.err)
			}
			sum += r.val
		case <-ctx.Done():
			return 0, context.Cause(ctx)
		}
	}
	return sum, nil
}
