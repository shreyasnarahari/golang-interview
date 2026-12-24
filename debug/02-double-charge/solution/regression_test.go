package payments

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// The charge takes a second of virtual time, so all requests overlap every time.
func TestOneKeyIsChargedOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var charges atomic.Int32
		s := New(func(amount int) (Receipt, error) {
			charges.Add(1)
			time.Sleep(time.Second)
			return Receipt{"ch", amount}, nil
		})
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() { _, _ = s.Pay("order-1", 100) })
		}
		wg.Wait()
		if n := charges.Load(); n != 1 {
			t.Errorf("charged %d times; want 1", n)
		}
	})
}
