// Package traffic adds up how much each path of a web server has sent.
//
// The input is a log with one request per line: method, path, status and number of
// bytes, separated by single spaces. Empty lines are skipped. A line with another
// number of fields, or whose last field is not a number, is an error that names the
// line.
package traffic

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// Sum returns the number of bytes for each path.
func Sum(r io.Reader) (map[string]int64, error) {
	sums := make(map[string]*int64)
	lines := bufio.NewReader(r)
	var long []byte // holds a line that does not fit into the buffer; used again
	for n := 1; ; n++ {
		line, err := lines.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			long = long[:0]
			for errors.Is(err, bufio.ErrBufferFull) {
				long = append(long, line...)
				line, err = lines.ReadSlice('\n')
			}
			long = append(long, line...)
			line = long
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if line = bytes.TrimSuffix(line, []byte("\n")); len(line) > 0 {
			if err := add(sums, line); err != nil {
				return nil, fmt.Errorf("line %d: %w", n, err)
			}
		}
		if err != nil { // the end of the input
			break
		}
	}
	out := make(map[string]int64, len(sums))
	for path, sum := range sums {
		out[path] = *sum
	}
	return out, nil
}

// add counts one line. line is valid only during the call.
func add(sums map[string]*int64, line []byte) error {
	if n := bytes.Count(line, []byte(" ")) + 1; n != 4 {
		return fmt.Errorf("%d fields; want 4", n)
	}
	_, rest, _ := bytes.Cut(line, []byte(" "))
	path, rest, _ := bytes.Cut(rest, []byte(" "))
	_, size, _ := bytes.Cut(rest, []byte(" "))
	// The conversion does not allocate, because ParseInt does not keep its argument.
	n, err := strconv.ParseInt(string(size), 10, 64)
	if err != nil {
		return err
	}
	// Neither does this one: the compiler knows a lookup with a converted key.
	// Assigning to sums[string(path)] would allocate, so the map holds pointers.
	if sum := sums[string(path)]; sum != nil {
		*sum += n
		return nil
	}
	// A copy, because &n would move n to the heap on every call, also on those that
	// have returned above.
	first := n
	sums[string(path)] = &first
	return nil
}
