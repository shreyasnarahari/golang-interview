package exercises

import "io"

// WriteLog writes the line "<prefix>: <msg>\n" to w and returns the error from w.
//
// It passes the whole line to a single call of w.Write, so that lines from
// goroutines that share w never mix. Apart from the first few calls it does not
// allocate, so it must reuse its buffers.
func WriteLog(w io.Writer, prefix, msg string) error {
	panic("TODO: implement WriteLog")
}
