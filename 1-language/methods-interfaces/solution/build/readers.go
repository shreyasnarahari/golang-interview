// Package readers is the reference solution.
package readers

import (
	"errors"
	"hash/crc32"
	"io"
)

// Errors of the wrappers.
var (
	ErrTooLong  = errors.New("readers: input is too long")
	ErrChecksum = errors.New("readers: wrong checksum")
)

// MaxBytes returns a reader that fails if r has more than n bytes.
func MaxBytes(r io.Reader, n int64) io.Reader { return &maxReader{r: r, left: n} }

type maxReader struct {
	r    io.Reader
	left int64
	err  error // what comes after the last byte
}

func (m *maxReader) Read(p []byte) (int, error) {
	if m.err != nil || len(p) == 0 {
		return 0, m.err
	}
	// One byte more than allowed: only by asking for it can we find out whether the input
	// ends at the limit.
	if int64(len(p))-1 > m.left {
		p = p[:m.left+1]
	}
	n, err := m.r.Read(p)
	if int64(n) <= m.left {
		m.left -= int64(n)
		m.err = err
		return n, err
	}
	n = int(m.left)
	m.left, m.err = 0, ErrTooLong
	return n, m.err
}

// Counter knows how many bytes were read.
type Counter struct {
	N int64
}

// Count returns a reader that adds to c.N what is read through it. The two types differ
// only in their method sets. A single type with a WriteTo would claim something that is
// not true for every r.
func Count(r io.Reader, c *Counter) io.Reader {
	cr := &countReader{r, c}
	if wt, ok := r.(io.WriterTo); ok {
		return &countWriterTo{cr, wt}
	}
	return cr
}

type countReader struct {
	r io.Reader
	c *Counter
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.c.N += int64(n) // before the error is looked at: both can be there
	return n, err
}

type countWriterTo struct {
	*countReader
	wt io.WriterTo
}

func (c *countWriterTo) WriteTo(w io.Writer) (int64, error) {
	n, err := c.wt.WriteTo(w)
	c.c.N += n
	return n, err
}

// Verify returns a reader that checks the content at the end.
func Verify(r io.Reader, sum uint32) io.Reader { return &verifyReader{r: r, want: sum} }

type verifyReader struct {
	r         io.Reader
	want, got uint32
}

func (v *verifyReader) Read(p []byte) (int, error) {
	n, err := v.r.Read(p)
	v.got = crc32.Update(v.got, crc32.IEEETable, p[:n])
	if err == io.EOF && v.got != v.want { // io.EOF is never wrapped
		err = ErrChecksum
	}
	return n, err
}
