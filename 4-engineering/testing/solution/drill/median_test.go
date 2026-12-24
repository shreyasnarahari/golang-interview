package drill_test

import (
	"errors"
	"slices"
	"testing"

	drill "golang-interview/4-engineering/testing/drill"
)

// The original had an empty table and compared got with itself. Either one alone
// makes a test vacuous.
func TestMedian(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   []float64
		want float64
	}{
		{"one", []float64{7}, 7},
		{"odd", []float64{9, 1, 5}, 5},
		{"even", []float64{9, 1, 5, 2}, 3.5},
		{"negative", []float64{-1, -3}, -2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got, err := drill.Median(in)
			if err != nil || got != tt.want {
				t.Errorf("Median(%v) = %v, %v; want %v, nil", tt.in, got, err, tt.want)
			}
			if !slices.Equal(in, tt.in) {
				t.Errorf("Median changed its input from %v to %v", tt.in, in)
			}
		})
	}
}

func TestMedianOfNothing(t *testing.T) {
	if _, err := drill.Median(nil); !errors.Is(err, drill.ErrEmpty) {
		t.Errorf("error = %v; want ErrEmpty", err)
	}
}
