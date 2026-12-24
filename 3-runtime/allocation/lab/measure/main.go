// Command measure prints the facts that the lab asks about. Read it after you have
// written down your predictions.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

type point struct{ x, y int }

func newPoint(x int) *point { return &point{x, x} }

//go:noinline
func newPointNotInlined(x int) *point { return &point{x, x} }

//go:noinline
func call(f func() int) int { return f() }

// Variables, so that the compiler does not know the values.
var (
	sink          any
	total         = 1000
	four, sixteen = 4, 16
	thousand      = 1000
	key           = []byte("key")
	table         = map[string]int{"key": 1}
	unsorted      struct {
		a bool
		b int64
		c bool
	}
	sortedBySize struct {
		b    int64
		a, c bool
	}
	million = 1_000_000
)

func main() {
	allocs := func(f func()) float64 { return testing.AllocsPerRun(1000, f) }
	err := json.NewEncoder(os.Stdout).Encode(map[string]float64{
		"fprintln-constant":   allocs(func() { fmt.Fprintln(io.Discard, 42) }),
		"any-changing":        allocs(func() { total++; sink = total }),
		"make-4":              allocs(func() { s := make([]int, four); s[0] = 1; total += len(s) }),
		"make-16":             allocs(func() { s := make([]int, sixteen); s[0] = 1; total += len(s) }),
		"pointer-inlined":     allocs(func() { p := newPoint(1); total += p.x }),
		"pointer-not-inlined": allocs(func() { p := newPointNotInlined(1); total += p.x }),
		"append-1000": allocs(func() {
			var s []int
			for i := range thousand {
				s = append(s, i)
			}
			total += len(s)
		}),
		"map-lookup": allocs(func() { total += table[string(key)] }),
		"closure": allocs(func() {
			n := total
			total = call(func() int { n++; return n })
		}),
		"builder": allocs(func() {
			var b strings.Builder
			b.Grow(64)
			b.WriteString("one")
			b.WriteString("two")
			total += len(b.String())
		}),
		"struct-size":        float64(unsafe.Sizeof(unsorted)),
		"struct-size-sorted": float64(unsafe.Sizeof(sortedBySize)),
		"map-after-delete":   mapAfterDelete(),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func heapInUse() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc)
}

func mapAfterDelete() (percent float64) {
	before := heapInUse()
	m := make(map[int]int)
	for i := range million {
		m[i] = i
	}
	full := heapInUse() - before
	for i := range million {
		delete(m, i)
	}
	empty := heapInUse() - before
	runtime.KeepAlive(m)
	return 100 * empty / full
}
