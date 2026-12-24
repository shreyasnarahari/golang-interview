// Package records is the repaired version.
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
		// line is part of the scanner's buffer, and valid until the next Scan.
		line := bytes.TrimSpace(lines.Bytes())
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		name, value, ok := bytes.Cut(line, []byte(":"))
		if !ok {
			return nil, fmt.Errorf("line %d: no colon in %q", n, line)
		}
		out = append(out, Record{
			Name:  bytes.Clone(bytes.TrimSpace(name)),
			Value: bytes.Clone(bytes.TrimSpace(value)),
		})
	}
	return out, lines.Err()
}
