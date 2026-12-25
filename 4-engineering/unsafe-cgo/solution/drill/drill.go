// Package drill holds the reference solutions.
package drill

import "unsafe"

// String returns a string with the memory of b. It is for a caller that will never write to b
// again.
func String(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b)) // for len 0, any pointer is allowed
}

// Bytes returns the memory of s as a slice, for functions that take a []byte and only read
// it. Its capacity is its length.
func Bytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// Uint32s returns b as numbers in the byte order of this machine. It returns false, and no
// view, if that is not possible: if the length does not fit, or if the first byte is at an
// address where no uint32 can be.
func Uint32s(b []byte) ([]uint32, bool) {
	const size = unsafe.Sizeof(uint32(0))
	p := unsafe.Pointer(unsafe.SliceData(b))
	// The address becomes a number only for this comparison, and never a pointer again.
	if uintptr(len(b))%size != 0 || uintptr(p)%unsafe.Alignof(uint32(0)) != 0 {
		return nil, false
	}
	return unsafe.Slice((*uint32)(p), uintptr(len(b))/size), true
}

// Header is the beginning of a message in memory.
type Header struct {
	Kind   uint8
	Length uint32
	Data   [1]byte // the first of Length bytes; the others follow
}

// Payload returns the Length bytes that begin at h.Data. size is the number of bytes that
// the memory behind h has altogether, from its first byte on. If the payload does not fit
// into it, Payload returns nil.
func Payload(h *Header, size uintptr) []byte {
	const offset = unsafe.Offsetof(Header{}.Data) // and not Sizeof: there is padding at the end
	if size < offset || uintptr(h.Length) > size-offset {
		return nil
	}
	// From h and not from &h.Data: that pointer may only be used for one byte.
	return unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(h), offset)), h.Length)
}
