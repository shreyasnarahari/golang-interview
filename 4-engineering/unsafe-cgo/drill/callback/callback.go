// Package callback is the second drill: Go memory that contains pointers goes to C, and C
// calls back into Go. The C library is in lib.h.
//
// C must never keep a Go pointer that is not pinned, and the runtime checks some of that. See
// https://pkg.go.dev/cmd/cgo#hdr-Passing_pointers.
package callback

// #include "lib.h"
import "C"

// Sum returns the sum of all bytes in the parts. It calls the C function sum once, and does
// not copy the parts.
func Sum(parts [][]byte) uint64 {
	panic("TODO: implement Sum")
}

// Visit calls f with the numbers from 0 to n-1, until f returns false. The loop is in C
// (visit_go). f may be a closure, and may call Visit itself. If f panics, the panic comes out
// of Visit.
func Visit(n int, f func(i int) bool) {
	panic("TODO: implement Visit")
}

// goVisit is called by C for each number, with the value that Visit has passed to visit_go.
//
//export goVisit
func goVisit(i C.int, user C.uintptr_t) C.int {
	panic("TODO: implement goVisit")
}
