// Package drill has four benchmarks to judge. See the README.
package drill

import (
	"slices"
	"strings"
)

// Mix is the final step of a hash function.
func Mix(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	return x
}

// Sort sorts numbers.
func Sort(ns []int) { slices.Sort(ns) }

// CountWords returns the number of words in a text.
func CountWords(text string) int { return len(strings.Fields(text)) }

// Reverse returns s backwards.
func Reverse(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}
