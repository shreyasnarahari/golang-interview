// Package drill: four small functions about who shares memory with whom.
package drill

import "unique"

// Split returns the first i elements of s and the rest, without copying anything.
// Appending to the first part must never change the second one.
func Split(s []int, i int) (first, rest []int) {
	panic("TODO: implement Split")
}

// Title returns the first line of a document, without its newline. The document can have
// many megabytes, and the caller keeps the title for a long time but not the document.
// So the title must not keep the document in memory.
func Title(document string) string {
	panic("TODO: implement Title")
}

// Reverse returns s with its characters in reverse order. A byte that is not part of
// valid UTF-8 counts as a character. So the result has the same bytes as s, none is lost
// or replaced, and if s is valid, Reverse(Reverse(s)) == s.
func Reverse(s string) string {
	panic("TODO: implement Reverse")
}

// Label is a short text that occurs millions of times with few different values, such as
// the name of a country. A Label has the size of a pointer. Two of them are equal (==) if
// and only if their texts are equal.
type Label struct {
	_ unique.Handle[string] // a hint; name it as you like
}

// NewLabel returns the label for a text.
func NewLabel(text string) Label {
	panic("TODO: implement NewLabel")
}

// String returns the text of the label. For the zero Label, that is "".
func (l Label) String() string {
	panic("TODO: implement String")
}
