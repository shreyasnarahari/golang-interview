package sessions

import (
	"runtime"
	"testing"
	"time"
)

func TestTouchingOneSessionNeedsNoMemory(t *testing.T) {
	s := New(time.Hour)
	inUse := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	s.Touch("ann")
	before := inUse()
	for range 100_000 {
		s.Touch("ann")
	}
	if after := inUse(); after > before+1<<20 {
		t.Errorf("100,000 calls for one user left %d KiB behind", (after-before)>>10)
	}
	runtime.KeepAlive(s)
}
