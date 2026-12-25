// Package callback is the reference solution of the second drill.
package callback

// #include "lib.h"
import "C"

import (
	"runtime"
	"runtime/cgo"
	"unsafe"
)

// Sum returns the sum of all bytes in the parts. It calls the C function sum once, and does
// not copy the parts.
func Sum(parts [][]byte) uint64 {
	// The runtime allows a pointer to Go memory as an argument. But this memory has pointers
	// to other Go memory in it, and that is allowed only if the others are pinned.
	var pinner runtime.Pinner
	defer pinner.Unpin()
	var list []C.struct_part
	for _, p := range parts {
		if len(p) == 0 {
			continue // has nothing to pin
		}
		pinner.Pin(&p[0])
		list = append(list, C.struct_part{data: (*C.uint8_t)(unsafe.Pointer(&p[0])), length: C.size_t(len(p))})
	}
	return uint64(C.sum(unsafe.SliceData(list), C.size_t(len(list))))
}

// Visit calls f with the numbers from 0 to n-1, until f returns false. The loop is in C
// (visit_go). f may be a closure, and may call Visit itself. If f panics, the panic comes out
// of Visit.
func Visit(n int, f func(i int) bool) {
	h := cgo.NewHandle(f) // a number that C can keep, and that means nothing to it
	defer h.Delete()      // also after a panic; nobody else frees it
	C.visit_go(C.int(n), C.uintptr_t(h))
}

// goVisit is called by C for each number, with the value that Visit has passed to visit_go.
//
//export goVisit
func goVisit(i C.int, user C.uintptr_t) C.int {
	if cgo.Handle(user).Value().(func(int) bool)(int(i)) {
		return 1
	}
	return 0
}
