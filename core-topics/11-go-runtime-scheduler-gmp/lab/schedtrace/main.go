// Command schedtrace spawns far more busy goroutines than there are Ps, so
// GODEBUG=schedtrace output shows runnable goroutines piling up in the local
// and global run queues.
//
// It stops by itself after 4 seconds. See ../README.md for how to run it.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	fmt.Printf("NumCPU=%d GOMAXPROCS=%d\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))

	// Closing a channel wakes every receiver. time.After would deliver a single
	// value: one goroutine would stop, and the others would spin forever.
	stop := make(chan struct{})
	time.AfterFunc(4*time.Second, func() { close(stop) })
	var wg sync.WaitGroup
	for range 4 * runtime.NumCPU() {
		wg.Go(func() {
			sum := 0
			for {
				select {
				case <-stop:
					fmt.Println("checksum:", sum)
					return
				default:
					sum++
				}
			}
		})
	}
	wg.Wait()
}
