// Package pipeline adds up the numbers in the lines of an uploaded file.
package pipeline

import (
	"context"
	"fmt"
)

type parsed struct {
	line int
	val  int
	err  error
}

// Sum parses the lines with several workers and returns the sum. It returns an
// error as soon as one line cannot be parsed, or ctx ends.
func Sum(ctx context.Context, lines []string, workers int, parse func(string) (int, error)) (int, error) {
	todo := make(chan int)
	go func() {
		defer close(todo)
		for i := range lines {
			todo <- i
		}
	}()

	results := make(chan parsed)
	for range workers {
		go func() {
			for i := range todo {
				val, err := parse(lines[i])
				results <- parsed{i, val, err}
			}
		}()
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
