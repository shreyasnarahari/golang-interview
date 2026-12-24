package pipeline

import (
	"strconv"
	"testing"
	"testing/synctest"
)

// The bubble fails the test if a goroutine is still blocked at the end.
func TestABadLineLeavesNoGoroutineBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if _, err := Sum(t.Context(), []string{"x", "1", "2", "3", "4", "5"}, 3, strconv.Atoi); err == nil {
			t.Error("a bad line was accepted")
		}
	})
}
