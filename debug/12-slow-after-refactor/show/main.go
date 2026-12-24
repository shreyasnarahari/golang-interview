// Command show writes a report and says what it cost.
//
//	go run ./debug/12-slow-after-refactor/show              prints the cost
//	go run ./debug/12-slow-after-refactor/show mem.out      writes a profile of all allocations
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	report "golang-interview/debug/12-slow-after-refactor"
)

func main() {
	runtime.MemProfileRate = 4096 // more samples than usual, because the program is short
	events := make([]report.Event, 20_000)
	for i := range events {
		events[i] = report.Event{
			Time: time.Unix(int64(i), 0), Source: "api", Message: "request served",
			Labels: map[string]string{"zone": "eu-1", "method": "GET", "status": "200"},
		}
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	if err := report.Write(io.Discard, events); err != nil {
		fmt.Println(err)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	n := uint64(len(events))
	fmt.Printf("%d events in %v: %d allocations and %d bytes for each event\n",
		n, elapsed.Round(time.Millisecond), (after.Mallocs-before.Mallocs)/n, (after.TotalAlloc-before.TotalAlloc)/n)
	if len(os.Args) > 1 {
		f, err := os.Create(os.Args[1])
		if err == nil {
			err = pprof.Lookup("allocs").WriteTo(f, 0)
		}
		if err != nil {
			fmt.Println(err)
		}
	}
}
