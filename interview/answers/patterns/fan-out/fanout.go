// Package fanout is the answer.
package fanout

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Backend answers a query. It may take long, but it respects its context.
type Backend func(ctx context.Context, query string) ([]string, error)

// Result is what came from one backend.
type Result struct {
	Backend string
	Hits    []string
	Err     error
}

// Search asks all backends at the same time, but at most limit at once.
func Search(ctx context.Context, query string, backends map[string]Backend, limit int) []Result {
	names := slices.Sorted(maps.Keys(backends))
	results := make([]Result, len(names)) // each goroutine writes only its own element
	slots := make(chan struct{}, max(limit, 1))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			results[i].Backend = name
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				results[i].Err = context.Cause(ctx)
				return
			}
			results[i].Hits, results[i].Err = ask(ctx, backends[name], query)
		})
	}
	wg.Wait() // short, because every backend respects ctx
	return results
}

func ask(ctx context.Context, b Backend, query string) (hits []string, err error) {
	defer func() {
		if r := recover(); r != nil {
			hits, err = nil, fmt.Errorf("fanout: backend panicked: %v", r)
		}
	}()
	hits, err = b(ctx, query)
	if err != nil && ctx.Err() != nil {
		return nil, context.Cause(ctx) // not the backend's version of it
	}
	return hits, err
}
