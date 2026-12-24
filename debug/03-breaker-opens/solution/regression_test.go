package breaker

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("down")

func fail() error { return errDown }
func ok() error   { return nil }

func TestOnlyFailuresInARowCount(t *testing.T) {
	b := New(3, time.Minute)
	for range 10 {
		_ = b.Do(fail)
		if err := b.Do(ok); err != nil {
			t.Fatalf("the breaker opened although every second call worked: %v", err)
		}
	}
}

func TestOneProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1, time.Minute)
		_ = b.Do(fail)
		time.Sleep(time.Minute)
		go func() { _ = b.Do(func() error { time.Sleep(time.Second); return nil }) }()
		synctest.Wait() // the probe is on its way
		if err := b.Do(ok); !errors.Is(err, ErrOpen) {
			t.Errorf("a second call during the probe: %v; want ErrOpen", err)
		}
		time.Sleep(time.Second)
	})
}
