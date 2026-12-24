package abs

import "testing"

func TestMine(t *testing.T) {
	if got := Abs(-2); got != 2 {
		t.Errorf("Abs(-2) = %d", got)
	}
}
