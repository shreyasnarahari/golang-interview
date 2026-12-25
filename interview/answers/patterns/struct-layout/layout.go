// Package layout is the answer.
package layout

import (
	"cmp"
	"slices"
)

// Field is a field of a struct.
type Field struct {
	Name        string
	Size, Align uintptr
}

func roundUp(n, multiple uintptr) uintptr { return (n + multiple - 1) / multiple * multiple }

// Offsets returns where each field begins, and the size of the struct.
func Offsets(fields []Field) (offsets []uintptr, size uintptr) {
	largest := uintptr(1)
	for _, f := range fields {
		size = roundUp(size, f.Align)
		offsets = append(offsets, size)
		size += f.Size
		largest = max(largest, f.Align)
	}
	if n := len(fields); n > 0 && fields[n-1].Size == 0 && size > 0 {
		size++
	}
	return offsets, roundUp(size, largest)
}

// Pack returns the fields in an order with the smallest possible size of the struct.
//
// With descending alignment, each field ends at a multiple of its own alignment, and so of
// that of the next one: there are no gaps in between. What is left is the rest at the end,
// which no order avoids. Fields of size 0 come first, where they cost nothing.
func Pack(fields []Field) []Field {
	packed := slices.Clone(fields)
	slices.SortStableFunc(packed, func(a, b Field) int {
		if (a.Size == 0) != (b.Size == 0) {
			if a.Size == 0 {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.Align, a.Align)
	})
	return packed
}
