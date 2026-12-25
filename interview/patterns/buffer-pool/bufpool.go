// Package bufpool builds byte slices in buffers that are used again.
package bufpool

import "bytes"

// Pool lends buffers. The zero value is ready to use. All methods may be called at the same
// time.
type Pool struct{}

// MaxKept is the capacity up to which a buffer is kept for others.
const MaxKept = 64 << 10

// Build calls write with an empty buffer, and returns a copy of what is in it afterwards. If
// write returns an error, Build returns nil and that error. If it panics, the panic goes on.
//
//  1. The result belongs to the caller. Nobody ever writes into it again.
//  2. In the long run, the only allocation is the one for the result.
//  3. A buffer that has grown beyond MaxKept is not used again.
//  4. A buffer is never used by two calls at once, also not after a panic.
func (p *Pool) Build(write func(b *bytes.Buffer) error) ([]byte, error) {
	panic("TODO: implement Build")
}
