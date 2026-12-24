// Package drill: three iterators. In each one, the interesting part is the end.
package drill

import (
	"io"
	"iter"
)

// Take yields the first n values of seq. It never asks seq for one more than that, because
// the next value may take a long time, or never come.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	panic("TODO: implement Take")
}

// Lines yields the lines of a file, without their newlines, and no error with them.
//
// The file is opened when a loop begins, and closed when it ends, in every way: at the end
// of the file, after a break, a return or a panic in the body. The same iterator can be used
// for several loops, and each one opens the file again. If opening, reading or closing at
// the end of the file fails, the last pair is an empty line with the error.
func Lines(open func() (io.ReadCloser, error)) iter.Seq2[string, error] {
	panic("TODO: implement Lines")
}

// Zip yields pairs, one value from each side, until one of the two ends. When it stops for
// whatever reason, it stops both sides, so that they can clean up.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	panic("TODO: implement Zip")
}
