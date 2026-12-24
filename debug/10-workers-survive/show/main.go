// Command show shuts down a service in the way most services do: first the context
// ends, and later somebody calls Stop.
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"

	dispatch "golang-interview/debug/10-workers-survive"
)

func main() {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	p := dispatch.Start(ctx, 3, 10)
	for range 5 {
		p.Submit(func() { time.Sleep(time.Millisecond) })
	}
	cancel()
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("half a second after the context ended, %d workers are still there\n", runtime.NumGoroutine()-before)
	p.Stop()
	fmt.Println("stopped; a last request comes in")
	fmt.Println("accepted:", p.Submit(func() {}))
}
