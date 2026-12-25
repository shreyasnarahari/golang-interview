// Package layout calculates how the gc compiler lays out structs.
package layout

// Field is a field of a struct: its size, and its alignment, which is 1, 2, 4 or 8. The size is
// a multiple of the alignment, and can be 0.
type Field struct {
	Name        string
	Size, Align uintptr
}

// Offsets returns where each field begins, and the size of the struct:
//
//   - A field begins at the next multiple of its alignment.
//   - The size is a multiple of the largest alignment, so that arrays work.
//   - If the last field has size 0 and the struct does not, the compiler counts it as 1 byte
//     long. Otherwise, a pointer to it would lead out of the struct, to somebody else.
func Offsets(fields []Field) (offsets []uintptr, size uintptr) {
	panic("TODO: implement Offsets")
}

// Pack returns the fields in an order with the smallest possible size of the struct. Fields
// that could swap places without a difference keep their order. The argument is not changed.
func Pack(fields []Field) []Field {
	panic("TODO: implement Pack")
}
