// Package records is the reference solution.
//
// There is one use of unsafe, in view, with the reasons next to it. Everything around it is
// ordinary code that makes sure that its conditions are met.
package records

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"unsafe"
)

// ErrFormat says that the buffer does not hold records.
var ErrFormat = errors.New("records: invalid format")

const headerSize = 8

// littleEndian is a constant for the compiler, so the other branch costs nothing.
var littleEndian = binary.NativeEndian.Uint16([]byte{1, 0}) == 1

// Reader reads the records in a buffer. It is not for several goroutines at once.
type Reader struct {
	buf    []byte
	offset int // of the next record; it does not move after an error
	closed bool
}

// NewReader returns a Reader for buf. The caller must not change buf before Close.
func NewReader(buf []byte) *Reader { return &Reader{buf: buf} }

func (r *Reader) check() {
	if r.closed {
		panic("records: used after Close")
	}
}

// Next returns the next record, or io.EOF at the end. After ErrFormat, it returns ErrFormat
// again.
func (r *Reader) Next() (Record, error) {
	r.check()
	rest := r.buf[r.offset:]
	if len(rest) == 0 {
		return Record{}, io.EOF
	}
	rec, size, ok := parse(rest)
	if !ok {
		return Record{}, ErrFormat
	}
	r.offset += size
	rec.r = r
	return rec, nil
}

// parse decodes the record at the beginning of b.
func parse(b []byte) (rec Record, size int, ok bool) {
	if len(b) < headerSize {
		return Record{}, 0, false
	}
	// Two numbers below 2^32 cannot overflow in 64 bits: 2^32 names and 8 * 2^32 bytes.
	nameSize := uint64(binary.LittleEndian.Uint32(b))
	count := uint64(binary.LittleEndian.Uint32(b[4:]))
	padded := (nameSize + 7) &^ 7
	if uint64(len(b)-headerSize) < padded+8*count {
		return Record{}, 0, false
	}
	b = b[headerSize:]
	for _, c := range b[nameSize:padded] {
		if c != 0 {
			return Record{}, 0, false
		}
	}
	end := padded + 8*count
	return Record{name: b[:nameSize], values: b[padded:end]}, headerSize + int(end), true
}

// Close ends the use of the buffer. The caller may change it afterwards.
func (r *Reader) Close() {
	r.closed = true
	r.buf = nil
}

// Record is one record in the buffer of a Reader.
type Record struct {
	r            *Reader
	name, values []byte // in the buffer
}

// Name returns the name. It is a copy, because a string must never change, and the buffer
// will.
func (rec Record) Name() string {
	rec.r.check()
	return string(rec.name)
}

// Len returns the number of values.
func (rec Record) Len() int {
	rec.r.check()
	return len(rec.values) / 8
}

// Values calls use with all values. use must not keep the slice, and must not change it.
func (rec Record) Values(use func(values []float64)) {
	rec.r.check()
	values, ok := view(rec.values)
	if !ok {
		values = make([]float64, len(rec.values)/8)
		for i := range values {
			values[i] = math.Float64frombits(binary.LittleEndian.Uint64(rec.values[8*i:]))
		}
	}
	use(values)
}

// view returns the bytes as numbers in the same memory, if that is possible.
//
// Why this is allowed: every bit pattern is a valid float64. The address is checked to be a
// multiple of its alignment. The length covers only whole numbers that are in b. The result
// has a real pointer into the array of b, so the garbage collector keeps it. And its capacity
// is its length, so that append copies.
func view(b []byte) ([]float64, bool) {
	p := unsafe.Pointer(unsafe.SliceData(b))
	if !littleEndian || uintptr(p)%unsafe.Alignof(float64(0)) != 0 {
		return nil, false
	}
	return unsafe.Slice((*float64)(p), len(b)/8), true
}

// Append appends a record to buf, whose length has to be a multiple of 8, and returns the
// result.
func Append(buf []byte, name string, values []float64) []byte {
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(name)))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(values)))
	buf = append(buf, name...)
	for len(buf)%8 != 0 {
		buf = append(buf, 0)
	}
	for _, v := range values {
		buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(v))
	}
	return buf
}
