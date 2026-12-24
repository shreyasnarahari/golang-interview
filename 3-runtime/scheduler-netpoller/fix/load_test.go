package docs

import (
	"context"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

// TestLoad shows the problem. It never fails. With 4 Ps, 40 clients render all the
// time, and a cheap request comes in every 3 ms.
//
//	go test -v -run Load ./3-runtime/scheduler-netpoller/fix
func TestLoad(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	s := New(map[string]string{"a": "A"})
	ctx, cancel := context.WithCancel(t.Context())
	var clients sync.WaitGroup
	for range 40 {
		clients.Go(func() {
			for ctx.Err() == nil {
				_, _ = s.Render(ctx, "a", 60)
			}
		})
	}
	const requests = 300
	latencies := make([]time.Duration, requests)
	begin := time.Now()
	for i := range requests {
		// The latency counts from the moment at which the request should have been sent.
		// If the sender itself is late, the user has to wait for that too.
		due := begin.Add(time.Duration(i) * 3 * time.Millisecond)
		time.Sleep(time.Until(due))
		clients.Go(func() {
			s.Lookup("a")
			latencies[i] = time.Since(due)
		})
	}
	cancel()
	clients.Wait()
	slices.Sort(latencies)
	t.Logf("cheap requests: median %v, 99th percentile %v", latencies[requests/2], latencies[requests*99/100])
}
