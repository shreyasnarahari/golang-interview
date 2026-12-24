package sum

import "testing"

func TestEmpty(t *testing.T) {
	if got := Sum(nil); got != 0 {
		t.Errorf("Sum = %d; want 0", got)
	}
}
