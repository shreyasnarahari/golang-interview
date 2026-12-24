// Package drill holds code that is given and correct, with tests that are not
// good enough. Improve the tests. Do not change the code.
package drill

import (
	"errors"
	"slices"
)

// ErrEmpty is returned for an empty input.
var ErrEmpty = errors.New("drill: no values")

// Median returns the middle value of ns, or the mean of the two middle values.
// It does not change ns. It returns ErrEmpty if ns is empty.
func Median(ns []float64) (float64, error) {
	if len(ns) == 0 {
		return 0, ErrEmpty
	}
	sorted := slices.Sorted(slices.Values(ns))
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid], nil
	}
	return (sorted[mid-1] + sorted[mid]) / 2, nil
}
