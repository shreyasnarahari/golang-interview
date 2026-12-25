// Package drill has the patterns that package unsafe allows. All functions work without a
// copy and without an allocation, unless the comment says otherwise.
package drill

// String returns a string with the memory of b. It is for a caller that will never write to b
// again.
func String(b []byte) string {
	panic("TODO: implement String")
}

// Bytes returns the memory of s as a slice, for functions that take a []byte and only read
// it. Its capacity is its length.
func Bytes(s string) []byte {
	panic("TODO: implement Bytes")
}

// Uint32s returns b as numbers in the byte order of this machine. It returns false, and no
// view, if that is not possible: if the length does not fit, or if the first byte is at an
// address where no uint32 can be.
func Uint32s(b []byte) ([]uint32, bool) {
	panic("TODO: implement Uint32s")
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
	panic("TODO: implement Payload")
}
