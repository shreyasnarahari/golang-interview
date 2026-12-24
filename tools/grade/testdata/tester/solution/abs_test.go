package abs

import "testing"

func TestAbs(t *testing.T) {
	for n, want := range map[int]int{-2: 2, 3: 3} {
		if got := Abs(n); got != want {
			t.Errorf("Abs(%d) = %d; want %d", n, got, want)
		}
	}
}
