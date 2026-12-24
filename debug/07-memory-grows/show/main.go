// Command show simulates one user who is very active.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	sessions "golang-interview/debug/07-memory-grows"
)

func main() {
	s := sessions.New(24 * time.Hour)
	for i := range 6 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		fmt.Printf("%7d requests: %d session, %3d MiB of heap in use\n", i*200_000, s.Active(), m.HeapAlloc>>20)
		for range 200_000 {
			s.Touch("ann")
		}
	}
	if len(os.Args) > 1 { // name of a file for the heap profile
		f, err := os.Create(os.Args[1])
		if err == nil {
			err = pprof.WriteHeapProfile(f)
		}
		if err != nil {
			fmt.Println(err)
		}
	}
	runtime.KeepAlive(s)
}
