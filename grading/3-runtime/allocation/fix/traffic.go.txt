// Package traffic adds up how much each path of a web server has sent.
//
// The input is a log with one request per line: method, path, status and number of
// bytes, separated by single spaces. Empty lines are skipped. A line with another
// number of fields, or whose last field is not a number, is an error that names the
// line.
package traffic

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Sum returns the number of bytes for each path.
func Sum(r io.Reader) (map[string]int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	sums := make(map[string]int64)
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, " ")
		if len(fields) != 4 {
			return nil, fmt.Errorf("line %d: %d fields; want 4", i+1, len(fields))
		}
		n, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		path := fmt.Sprintf("%s", fields[1])
		sums[path] += n
	}
	return sums, nil
}
