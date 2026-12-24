// Package c exports orders as text.
//
//   - Export writes one line per order, "id;customer;cents\n", in the given order.
//   - It returns the first error of w, and then writes no more.
package c

import (
	"bufio"
	"io"
	"strconv"
)

// Order is one line of the export.
type Order struct {
	ID       int
	Customer string
	Cents    int
}

// Export writes the orders to w. It needs one buffer, whatever their number is.
func Export(w io.Writer, orders []Order) error {
	out := bufio.NewWriter(w)
	for _, o := range orders {
		// AvailableBuffer is the free part of the buffer, so that the numbers are
		// formatted right where they are needed.
		line := strconv.AppendInt(out.AvailableBuffer(), int64(o.ID), 10)
		line = append(line, ';')
		line = append(line, o.Customer...)
		line = append(line, ';')
		line = strconv.AppendInt(line, int64(o.Cents), 10)
		if _, err := out.Write(append(line, '\n')); err != nil {
			return err
		}
	}
	return out.Flush()
}
