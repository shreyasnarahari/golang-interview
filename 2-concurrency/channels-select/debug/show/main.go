// Command show stops a busy controller and counts what is still there.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	controller "golang-interview/2-concurrency/channels-select/debug"
)

func main() {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	unavailable := func(context.Context, controller.Request) error {
		return errors.New("the API server is not available")
	}
	c := controller.New(100, 5, 50*time.Millisecond, unavailable)
	c.Start(ctx, 4)
	for i := range 200 {
		c.Enqueue(ctx, controller.Request{Name: fmt.Sprint("pod-", i)})
	}
	time.Sleep(20 * time.Millisecond)
	cancel()
	for i := range 5 {
		fmt.Printf("%5v after the shutdown: %d goroutines too many\n", time.Duration(i)*200*time.Millisecond, runtime.NumGoroutine()-before)
		time.Sleep(200 * time.Millisecond)
	}
	if len(os.Args) > 1 { // name of a profile
		if err := pprof.Lookup(os.Args[1]).WriteTo(os.Stdout, 1); err != nil {
			fmt.Println(err)
		}
	}
}
