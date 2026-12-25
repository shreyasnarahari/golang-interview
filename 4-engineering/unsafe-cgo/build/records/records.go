// Package records reads measurements from a buffer without copying them. Inside, it may use
// package unsafe. Outside, nobody has to know that.
//
// A buffer holds records one after the other, each at a multiple of 8 bytes from the start:
//
//	size   uint32  length of the name
//	count  uint32  number of values
//	name   [size]byte, and then zeros up to a multiple of 8
//	values [count]float64
//
// All numbers are little-endian.
//
//  1. No input causes a panic, or a read outside of the buffer. A buffer that does not have
//     the form above gives ErrFormat.
//  2. The result does not depend on where the buffer is in memory, nor on the machine.
//  3. If the values are at an address where float64 can be, on a little-endian machine, then
//     Values neither copies nor allocates, however many there are.
//  4. Nothing that a Record gives away outlives the buffer: what Name returns stays as it is
//     when the buffer is used for something else. What Values passes on is only for the time
//     of the call, and appending to it does not write into the buffer.
//  5. After Reader.Close, the methods of the Reader and of its Records panic, instead of
//     reading what is in the buffer now.
package records

import "errors"

// ErrFormat says that the buffer does not hold records.
var ErrFormat = errors.New("records: invalid format")

// Reader reads the records in a buffer. It is not for several goroutines at once.
type Reader struct{}

// NewReader returns a Reader for buf. The caller must not change buf before Close.
func NewReader(buf []byte) *Reader {
	panic("TODO: implement NewReader")
}

// Next returns the next record, or io.EOF at the end. After ErrFormat, it returns ErrFormat
// again.
func (r *Reader) Next() (Record, error) {
	panic("TODO: implement Next")
}

// Close ends the use of the buffer. The caller may change it afterwards.
func (r *Reader) Close() {
	panic("TODO: implement Close")
}

// Record is one record in the buffer of a Reader.
type Record struct{}

// Name returns the name.
func (rec Record) Name() string {
	panic("TODO: implement Name")
}

// Len returns the number of values.
func (rec Record) Len() int {
	panic("TODO: implement Len")
}

// Values calls use with all values. use must not keep the slice, and must not change it.
func (rec Record) Values(use func(values []float64)) {
	panic("TODO: implement Values")
}

// Append appends a record to buf, whose length has to be a multiple of 8, and returns the
// result.
func Append(buf []byte, name string, values []float64) []byte {
	panic("TODO: implement Append")
}
