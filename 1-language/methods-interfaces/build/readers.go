// Package readers has three wrappers around an io.Reader. They can be combined in any
// order, and they follow the whole contract of io.Reader. Read its documentation first.
//
//  1. Every wrapper returns all bytes that it gets, also those that come together with an
//     error or with io.EOF, and an error that it gets is passed on as it is.
//  2. A wrapper returns 0 bytes and no error only if the reader below does so, or if p is
//     empty.
//  3. MaxBytes passes on at most n bytes. If the input has exactly n, it ends normally. If
//     it has more, the n bytes come first, and then ErrTooLong.
//  4. Counter.N is the number of bytes that were passed on, at every moment.
//  5. Verify passes on everything. At the end of the input, it returns ErrChecksum instead
//     of io.EOF if the CRC-32 (IEEE) of all bytes is not the given one.
//  6. Count returns a reader that has the method WriteTo if and only if r has it, so that
//     io.Copy stays as fast as before. The bytes are counted in that case as well.
package readers

import (
	"errors"
	"io"
)

// Errors of the wrappers.
var (
	ErrTooLong  = errors.New("readers: input is too long")
	ErrChecksum = errors.New("readers: wrong checksum")
)

// MaxBytes returns a reader that fails if r has more than n bytes.
func MaxBytes(r io.Reader, n int64) io.Reader {
	panic("TODO: implement MaxBytes")
}

// Counter knows how many bytes were read.
type Counter struct {
	N int64
}

// Count returns a reader that adds to c.N what is read through it.
func Count(r io.Reader, c *Counter) io.Reader {
	panic("TODO: implement Count")
}

// Verify returns a reader that checks the content at the end.
func Verify(r io.Reader, sum uint32) io.Reader {
	panic("TODO: implement Verify")
}
