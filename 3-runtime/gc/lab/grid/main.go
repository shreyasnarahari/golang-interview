// Command grid shows what GOGC and GOMEMLIMIT buy, and what they cost. A program keeps
// 50 MiB alive and allocates 2 GiB of small objects, with each pair of settings.
package main

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

const mib = 1 << 20

type node struct {
	next *node
	data [6]int
}

var sink *node

func main() {
	live := make([]*node, 50*mib/64)
	for i := range live {
		live[i] = new(node)
	}
	fmt.Println("GOGC  GOMEMLIMIT  collections  GC share of CPU  peak heap   time")
	for _, limit := range []int64{math.MaxInt64, 100 * mib, 65 * mib} {
		for _, percent := range []int{50, 100, 400, -1} {
			if percent == -1 && limit == math.MaxInt64 {
				continue // would never collect
			}
			run(percent, limit)
		}
	}
	runtime.KeepAlive(live)
}

func run(percent int, limit int64) {
	debug.SetGCPercent(percent)
	debug.SetMemoryLimit(limit)
	runtime.GC()
	names := []metrics.Sample{
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/cpu/classes/total:cpu-seconds"},
		{Name: "/cpu/classes/idle:cpu-seconds"},
	}
	read := func() (cycles uint64, gc, busy float64) {
		runtime.GC() // updates the CPU classes
		metrics.Read(names)
		return names[0].Value.Uint64(), names[1].Value.Float64(), names[2].Value.Float64() - names[3].Value.Float64()
	}
	c0, gc0, busy0 := read()
	var peak uint64
	start := time.Now()
	for i := range 2 << 30 / 64 {
		sink = &node{}
		if i%(1<<18) == 0 {
			s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
			metrics.Read(s)
			peak = max(peak, s[0].Value.Uint64())
		}
	}
	elapsed := time.Since(start)
	c1, gc1, busy1 := read()
	gogc, lim := fmt.Sprint(percent), "none"
	if percent < 0 {
		gogc = "off"
	}
	if limit != math.MaxInt64 {
		lim = fmt.Sprintf("%d MiB", limit/mib)
	}
	fmt.Printf("%-5s %-11s %11d  %14.0f%%  %5d MiB  %5d ms\n", gogc, lim, c1-c0-1, 100*(gc1-gc0)/(busy1-busy0), peak/mib, elapsed.Milliseconds())
}
