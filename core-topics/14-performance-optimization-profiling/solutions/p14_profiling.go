package exercises

import (
	"bytes"
	"io"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// WriteLog writes the line "<prefix>: <msg>\n" to w and returns the error from w.
//
// It passes the whole line to a single call of w.Write, so that lines from
// goroutines that share w never mix. Apart from the first few calls it does not
// allocate, so it must reuse its buffers.
func WriteLog(w io.Writer, prefix, msg string) error {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf) // only after Write, which reads the buffer

	buf.WriteString(prefix)
	buf.WriteString(": ")
	buf.WriteString(msg)
	buf.WriteByte('\n')
	_, err := w.Write(buf.Bytes())
	return err
}
