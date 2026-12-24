package sum

import "testing"

func TestLastElementCounts(t *testing.T) {
	if got := Sum([]int{7}); got != 7 {
		t.Errorf("Sum = %d; want 7", got)
	}
}
