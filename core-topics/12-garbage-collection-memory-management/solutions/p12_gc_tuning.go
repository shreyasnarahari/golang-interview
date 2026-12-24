package exercises

import (
	"runtime"
	"runtime/debug"
)

// SetGCPacing sets the garbage collection target percentage, like the GOGC
// environment variable, and returns the previous setting.
func SetGCPacing(percent int) int {
	return debug.SetGCPercent(percent)
}

// GetHeapStats returns how many bytes of heap objects are allocated right now,
// and how many garbage collections have completed. The first number falls again
// when objects are freed.
func GetHeapStats() (uint64, uint32) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc, m.NumGC
}
