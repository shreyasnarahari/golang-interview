// Package drill holds the reference solutions.
package drill

import (
	"bytes"
	"sync"
)

// Sample is one measurement. The fields are in the order of their alignment, so
// there is no padding between them: 8 + 8 + 4 + 2 + 1 + 1 = 24 bytes instead of 40.
type Sample struct {
	Time   int64
	Value  float64
	Sensor uint32
	Flags  uint16
	Kind   uint8
	Valid  bool
}

const maxKept = 64 << 10

// The pool holds pointers. Putting a plain value into it would allocate, because
// Put takes an any.
var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// WithBuffer calls f with an empty buffer and returns a copy of what f wrote.
func WithBuffer(f func(*bytes.Buffer)) []byte {
	b := buffers.Get().(*bytes.Buffer)
	b.Reset() // whoever used it last has left something in it
	f(b)
	// The buffer goes back to the pool, and its memory with it. The caller must not
	// have a slice of it.
	out := bytes.Clone(b.Bytes())
	if b.Cap() <= maxKept {
		buffers.Put(b)
	}
	return out
}
