// Package records reads a simple text format: one record per line, a name, a colon,
// and a value. Empty lines and lines that begin with # are skipped.
//
// The records that Parse returns belong to the caller, who may keep and change them.
package records

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// Record is one line.
type Record struct {
	Name, Value []byte
}

// Parse reads all records.
func Parse(r io.Reader) ([]Record, error) {
	var out []Record
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		line := bytes.TrimSpace(lines.Bytes())
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		name, value, ok := bytes.Cut(line, []byte(":"))
		if !ok {
			return nil, fmt.Errorf("line %d: no colon in %q", n, line)
		}
		out = append(out, Record{Name: bytes.TrimSpace(name), Value: bytes.TrimSpace(value)})
	}
	return out, lines.Err()
}
