package drill

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrFormat is returned by Decode for input that Encode cannot have produced.
var ErrFormat = errors.New("drill: malformed list")

// Encode packs a list of strings into one string, which Decode unpacks. Each
// element is written as its length in bytes, a colon and the element itself.
func Encode(items []string) string {
	var b strings.Builder
	for _, s := range items {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte(':')
		b.WriteString(s)
	}
	return b.String()
}

// Decode is the inverse of Encode. It never panics, whatever the input is.
func Decode(s string) ([]string, error) {
	var items []string
	for s != "" {
		head, rest, ok := strings.Cut(s, ":")
		if !ok {
			return nil, fmt.Errorf("%w: no length in %q", ErrFormat, s)
		}
		n, err := strconv.Atoi(head)
		if err != nil || n < 0 || n > len(rest) || strconv.Itoa(n) != head {
			return nil, fmt.Errorf("%w: bad length %q", ErrFormat, head)
		}
		items = append(items, rest[:n])
		s = rest[n:]
	}
	return items, nil
}
