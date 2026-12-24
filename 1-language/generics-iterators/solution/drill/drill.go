// Package drill holds the reference solutions.
package drill

import (
	"bufio"
	"io"
	"iter"
)

// Take yields the first n values of seq.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return // even the first value would be one too many
		}
		left := n // not n itself: the iterator may be used again
		for v := range seq {
			left--
			if !yield(v) || left == 0 {
				return
			}
		}
	}
}

// Lines yields the lines of a file.
func Lines(open func() (io.ReadCloser, error)) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		f, err := open()
		if err != nil {
			yield("", err)
			return
		}
		closed := false
		// The body of the caller's loop runs inside of yield. If it panics, this function
		// is left in the middle, and only a defer still runs.
		defer func() {
			if !closed {
				_ = f.Close()
			}
		}()
		lines := bufio.NewScanner(f)
		for lines.Scan() {
			if !yield(lines.Text(), nil) {
				return
			}
		}
		closed = true
		closeErr := f.Close()
		if err := lines.Err(); err != nil {
			yield("", err)
		} else if closeErr != nil {
			yield("", closeErr)
		}
	}
}

// Zip yields pairs. A range loop can only follow one iterator. For the second one, Pull
// turns the loop inside out: next asks for a value when we want it.
func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		next, stop := iter.Pull(bs)
		defer stop()
		for a := range as {
			b, ok := next()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}
