// Command measure prints the facts that the lab asks about. Read it after you have
// written down your predictions.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
)

const mib = 1 << 20

// withPointer and withoutPointer have the same size.
type withPointer struct {
	next *withPointer
	data [3]int
}

type withoutPointer struct{ data [4]int }

var garbage []byte

func read(name string) metrics.Value {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	return s[0].Value
}

func goal(percent int) float64 {
	debug.SetGCPercent(percent)
	runtime.GC()
	return math.Round(float64(read("/gc/heap/goal:bytes").Uint64()) / mib)
}

// cycles returns how many collections it takes to make 1 GiB of garbage.
func cycles() float64 {
	runtime.GC()
	before := read("/gc/cycles/total:gc-cycles").Uint64()
	for range 1 << 14 {
		garbage = make([]byte, 64<<10)
	}
	return float64(read("/gc/cycles/total:gc-cycles").Uint64() - before)
}

// markCPU returns the CPU time that it takes to mark data a few times.
func markCPU(data any) float64 {
	total := func() float64 {
		return read("/cpu/classes/gc/mark/dedicated:cpu-seconds").Float64() +
			read("/cpu/classes/gc/mark/idle:cpu-seconds").Float64()
	}
	runtime.GC()
	before := total()
	for range 5 {
		runtime.GC()
	}
	runtime.KeepAlive(data)
	return total() - before
}

func main() {
	facts := make(map[string]float64)

	live := make([][]byte, 64)
	for i := range live {
		live[i] = make([]byte, mib)
	}
	facts["goal-50"] = goal(50)
	facts["goal-100"] = goal(100) // stays at 100
	facts["cycles-64"] = cycles()
	runtime.KeepAlive(live)
	live = nil
	runtime.GC()
	facts["cycles-empty"] = cycles()

	debug.SetGCPercent(-1)
	facts["cycles-off"] = cycles()
	debug.SetMemoryLimit(100 * mib)
	facts["cycles-limit"] = cycles()
	debug.SetMemoryLimit(math.MaxInt64)

	const n = 2_000_000
	end := new(withPointer)
	values := make([]withPointer, n)
	for i := range values {
		values[i].next = end
	}
	base := markCPU(values)
	values = nil
	plain := markCPU(make([]withoutPointer, n))
	pointers := make([]*withPointer, n)
	for i := range pointers {
		pointers[i] = &withPointer{next: end}
	}
	facts["pointers"] = markCPU(pointers) / base
	facts["no-pointers"] = math.Round(100 * plain / base)

	_ = values
	if err := json.NewEncoder(os.Stdout).Encode(facts); err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}
