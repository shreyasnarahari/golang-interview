// Package bufpool is the answer.
package bufpool

import (
	"bytes"
	"sync"
)

// Pool lends buffers.
type Pool struct {
	buffers sync.Pool // of *bytes.Buffer. A value instead of a pointer would be boxed, and so allocated
}

// MaxKept is the capacity up to which a buffer is kept for others.
const MaxKept = 64 << 10

// Build calls write with an empty buffer, and returns a copy of what is in it afterwards.
func (p *Pool) Build(write func(b *bytes.Buffer) error) ([]byte, error) {
	b, _ := p.buffers.Get().(*bytes.Buffer)
	if b == nil {
		b = new(bytes.Buffer)
	}
	b.Reset() // on the way out, not on the way in: then nobody has to trust those before
	// Without defer: after a panic, somebody may still have the buffer, so it is not put back.
	err := write(b)
	var result []byte
	if err == nil {
		result = bytes.Clone(b.Bytes()) // b.Bytes() belongs to the next caller too
	}
	if b.Cap() <= MaxKept {
		p.buffers.Put(b)
	}
	return result, err
}
