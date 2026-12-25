package symbols

import (
	"runtime"
	"strconv"
	"testing"
)

// The words have to survive a garbage collection, and what is allocated after it.
func TestWordsSurviveTheCollector(t *testing.T) {
	table := New()
	const n = 10_000
	for i := range n {
		table.ID("word" + strconv.Itoa(i))
	}
	runtime.GC()
	var others []*entry32
	for i := range 4 * n {
		others = append(others, &entry32{uint32(i), "something else"})
	}
	for i := range n {
		if got, ok := table.Word(uint32(i)); !ok || got != "word"+strconv.Itoa(i) {
			t.Fatalf("Word(%d) = %q, %t after a garbage collection", i, got, ok)
		}
	}
	runtime.KeepAlive(others)
}

// entry32 has the size of what the table used to allocate.
type entry32 struct {
	n uint32
	s string
}
