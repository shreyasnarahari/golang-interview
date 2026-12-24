package exercises

import (
	"runtime"
	"runtime/debug"
	"testing"
)

func TestSetGCPacing(t *testing.T) {
	original := debug.SetGCPercent(100)
	t.Cleanup(func() { debug.SetGCPercent(original) })

	if prev := SetGCPacing(200); prev != 100 {
		t.Errorf("SetGCPacing(200) = %d; want the previous setting, 100", prev)
	}
	if prev := SetGCPacing(50); prev != 200 {
		t.Errorf("SetGCPacing(50) = %d; want the previous setting, 200", prev)
	}
	if got := debug.SetGCPercent(100); got != 50 {
		t.Errorf("the setting is %d after SetGCPacing(50)", got)
	}
}

func TestHeapStatsFollowTheHeap(t *testing.T) {
	const size, tolerance = 64 << 20, 4 << 20
	runtime.GC()
	before, _ := GetHeapStats()

	kept := make([]byte, size)
	runtime.GC()
	during, _ := GetHeapStats()
	if grew := int64(during) - int64(before); grew < size-tolerance || grew > size+tolerance {
		t.Errorf("keeping 64 MiB changed the heap size by %d MiB", grew>>20)
	}
	runtime.KeepAlive(kept)

	kept = nil
	runtime.GC()
	after, _ := GetHeapStats()
	if left := int64(after) - int64(before); left > tolerance {
		t.Errorf("%d MiB still counted after the 64 MiB were freed", left>>20)
	}
	runtime.KeepAlive(kept)
}

func TestHeapStatsCountCollections(t *testing.T) {
	_, before := GetHeapStats()
	for range 3 {
		runtime.GC()
	}
	if _, after := GetHeapStats(); after < before+3 {
		t.Errorf("the count went from %d to %d during 3 collections", before, after)
	}
}
