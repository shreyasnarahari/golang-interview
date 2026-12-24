package drill_test

import (
	"sync/atomic"
	"testing"
	"time"

	drill "golang-interview/4-engineering/testing/drill"
)

// Drill 2. This test is slow, fails on a busy machine, and says nothing about
// when f runs. Use testing/synctest, and check the exact moment.
func TestDebouncer(t *testing.T) {
	var calls atomic.Int32
	d := drill.NewDebouncer(20*time.Millisecond, func() { calls.Add(1) })
	d.Trigger()
	time.Sleep(50 * time.Millisecond)
	if n := calls.Load(); n == 0 {
		t.Error("f was not called")
	}
}
