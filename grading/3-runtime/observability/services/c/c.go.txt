// Package c exports orders as text.
//
//   - Export writes one line per order, "id;customer;cents\n", in the given order.
//   - It returns the first error of w, and then writes no more.
package c

import (
	"fmt"
	"io"
	"strings"
)

// Order is one line of the export.
type Order struct {
	ID       int
	Customer string
	Cents    int
}

// Export writes the orders to w.
func Export(w io.Writer, orders []Order) error {
	var lines []string
	for _, o := range orders {
		lines = append(lines, fmt.Sprintf("%d;%s;%d", o.ID, o.Customer, o.Cents))
	}
	text := strings.Join(lines, "\n")
	if len(lines) > 0 {
		text += "\n"
	}
	_, err := w.Write([]byte(text))
	return err
}
