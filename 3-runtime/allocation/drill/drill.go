// Package drill: the layout of a struct, and the rules of sync.Pool.
package drill

import "bytes"

// Sample is one measurement. The service keeps 50 million of them in memory.
//
// Drill 1. Give it a size of at most 24 bytes. All fields keep their names and types.
type Sample struct {
	Valid  bool
	Time   int64
	Kind   uint8
	Value  float64
	Sensor uint32
	Flags  uint16
}

// WithBuffer calls f with an empty buffer and returns a copy of what f wrote.
//
// Drill 2. It takes its buffers from a sync.Pool. So for output of up to 64 KiB, the
// only allocation is the result, once the pool is warm. Buffers that have grown
// larger than that are not kept, so that one large request does not cost memory for
// ever. If f panics, no other caller gets its buffer.
func WithBuffer(f func(*bytes.Buffer)) []byte {
	panic("TODO: implement WithBuffer")
}
