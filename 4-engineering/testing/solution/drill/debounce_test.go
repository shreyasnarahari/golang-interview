package drill_test

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	drill "golang-interview/4-engineering/testing/drill"
)

func TestDebouncer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const wait = time.Hour // free, because the time is virtual
		var calls atomic.Int32 // virtual time does not order the accesses
		d := drill.NewDebouncer(wait, func() { calls.Add(1) })
		check := func(when string, want int32) {
			t.Helper()
			synctest.Wait() // until the timer's goroutine has finished
			if n := calls.Load(); n != want {
				t.Errorf("%s: f was called %d times; want %d", when, n, want)
			}
		}
		for range 3 { // each one starts the wait again
			d.Trigger()
			check("after Trigger", 0)
			time.Sleep(wait - time.Nanosecond)
			check("just before the end of the wait", 0)
		}
		time.Sleep(time.Nanosecond)
		check("at the end of the wait", 1)
		time.Sleep(10 * wait)
		check("long after", 1)
		d.Trigger()
		time.Sleep(wait)
		check("after a second series", 2)
	})
}
