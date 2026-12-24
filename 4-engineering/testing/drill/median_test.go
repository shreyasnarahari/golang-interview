package drill_test

import (
	"testing"

	drill "golang-interview/4-engineering/testing/drill"
)

// Drill 1. This test cannot fail. Find out why, then make it fail for a Median
// that is wrong.
func TestMedian(t *testing.T) {
	var tests []struct {
		in   []float64
		want float64
	}
	tests = append(tests[:0:0], tests...)
	for _, tt := range tests {
		got, err := drill.Median(tt.in)
		if err != nil {
			t.Fatal(err)
		}
		if got != got {
			t.Errorf("Median(%v) = %v; want %v", tt.in, got, tt.want)
		}
	}
}
