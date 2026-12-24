// Package drill holds the reference solutions.
package drill

import (
	"strings"
	"unicode/utf8"
	"unique"
)

// Split returns the first i elements of s and the rest. The third index limits the
// capacity of the first part, so that append has to allocate a new array.
func Split(s []int, i int) (first, rest []int) {
	return s[:i:i], s[i:]
}

// Title returns the first line of a document. A part of a string shares its memory with
// the whole, so it is copied.
func Title(document string) string {
	line, _, _ := strings.Cut(document, "\n")
	return strings.Clone(line)
}

// Reverse returns s with its characters in reverse order. A range loop would turn every
// invalid byte into U+FFFD, which has three bytes. So the original bytes are copied.
func Reverse(s string) string {
	b := make([]byte, 0, len(s))
	for len(s) > 0 {
		_, size := utf8.DecodeLastRuneInString(s)
		b = append(b, s[len(s)-size:]...)
		s = s[:len(s)-size]
	}
	return string(b)
}

// Label is a canonical text.
type Label struct {
	h unique.Handle[string]
}

// NewLabel returns the label for a text. The empty text is the zero Label, so that there
// is only one of them.
func NewLabel(text string) Label {
	if text == "" {
		return Label{}
	}
	return Label{unique.Make(text)}
}

// String returns the text of the label.
func (l Label) String() string {
	if l == (Label{}) {
		return "" // Value would panic
	}
	return l.h.Value()
}
