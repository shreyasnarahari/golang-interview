package exercises

import (
	"strings"
	"unicode/utf8"
)

// CountRunes returns the number of Unicode code points (runes) in a string.
// Each byte that is not part of valid UTF-8 counts as one rune.
func CountRunes(s string) int {
	return utf8.RuneCountInString(s)
}

// BuildStringConcatenation returns the parts joined together, byte for byte.
// The number of allocations must not grow in step with the number of parts.
func BuildStringConcatenation(parts []string) string {
	var builder strings.Builder
	for _, p := range parts {
		builder.WriteString(p)
	}
	return builder.String()
}
