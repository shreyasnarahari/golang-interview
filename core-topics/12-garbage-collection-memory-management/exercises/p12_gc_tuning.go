package exercises

// SetGCPacing sets the garbage collection target percentage, like the GOGC
// environment variable, and returns the previous setting.
func SetGCPacing(percent int) int {
	panic("TODO: implement SetGCPacing")
}

// GetHeapStats returns how many bytes of heap objects are allocated right now,
// and how many garbage collections have completed. The first number falls again
// when objects are freed.
func GetHeapStats() (uint64, uint32) {
	panic("TODO: implement GetHeapStats")
}
