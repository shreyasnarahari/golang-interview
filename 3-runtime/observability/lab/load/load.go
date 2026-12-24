// Package load puts the three services under load.
package load

import (
	"context"
	"fmt"
	"io"
	"runtime"
	"sync"
	"time"

	"golang-interview/3-runtime/observability/services/a"
	"golang-interview/3-runtime/observability/services/b"
	"golang-interview/3-runtime/observability/services/c"
)

// keep stands for the caches of a real service: a live heap with many pointers.
var keep []*[8]*int

// Run sends requests to one service for a while. What it returns is still in use.
func Run(name string, d time.Duration) (inUse any, err error) {
	var request func(worker, i int)
	switch name {
	case "a":
		s := a.New()
		inUse = s
		request = func(worker, i int) { s.Sign(fmt.Sprint("user-", worker), fmt.Sprint("message ", i)) }
	case "b":
		s := b.New()
		inUse = s
		request = func(_, i int) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
			defer cancel()
			_, _ = s.Wait(ctx, "coffee")
		}
	case "c":
		keep = make([]*[8]*int, 500_000)
		for i := range keep {
			keep[i] = new([8]*int)
		}
		orders := make([]c.Order, 20_000)
		for i := range orders {
			orders[i] = c.Order{ID: i, Customer: "somebody", Cents: i * 100}
		}
		inUse = orders
		request = func(int, int) { _ = c.Export(io.Discard, orders) }
	default:
		return nil, fmt.Errorf("no service %q; want a, b or c", name)
	}
	end := time.Now().Add(d)
	var workers sync.WaitGroup
	for w := range runtime.GOMAXPROCS(0) {
		workers.Go(func() {
			for i := 0; time.Now().Before(end); i++ {
				request(w, i)
			}
		})
	}
	workers.Wait()
	return inUse, nil
}
