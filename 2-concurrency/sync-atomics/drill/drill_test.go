package drill

import (
	"errors"
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// within fails the test if f does not return soon. The clock has to be real here:
// a goroutine that waits for a mutex stops the time in a synctest bubble.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("deadlock: %s", what)
	}
}

func TestEachAllowsEveryMethod(t *testing.T) {
	d := new(Directory)
	d.Set("ann", "1")
	d.Set("bob", "2")
	within(t, "f calls Number while a writer waits", func() {
		var wg sync.WaitGroup
		d.Each(func(name, number string) {
			wg.Go(func() { d.Set(name+"'s sister", "3") })
			time.Sleep(20 * time.Millisecond) // until the writer waits
			if got := d.Number(name); got != number {
				t.Errorf("Number(%q) = %q; want %q", name, got, number)
			}
		})
		wg.Wait()
	})
	within(t, "f calls Set", func() {
		d.Each(func(name, _ string) { d.Set(name, "9") })
	})
	n := 0
	d.Each(func(_, number string) {
		n++
		if number != "9" {
			t.Errorf("a number is %q; want 9", number)
		}
	})
	if n != 4 {
		t.Errorf("Each called f %d times; want 4", n)
	}
}

func TestLazyLoadsOnceAfterSuccess(t *testing.T) {
	var loads, running atomic.Int32
	l := NewLazy(func() (int, error) {
		if running.Add(1) > 1 {
			t.Error("two loads run at once")
		}
		defer running.Add(-1)
		time.Sleep(time.Millisecond)
		return int(loads.Add(1)), nil
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if v, err := l.Get(); v != 1 || err != nil {
				t.Errorf("Get = %d, %v; want 1, nil", v, err)
			}
		})
	}
	wg.Wait()
	if n := loads.Load(); n != 1 {
		t.Errorf("%d loads; want 1", n)
	}
}

func TestLazyTriesAgainAfterAnError(t *testing.T) {
	failure := errors.New("not yet")
	loads := 0
	l := NewLazy(func() (string, error) {
		if loads++; loads < 3 {
			return "half", failure
		}
		return "ready", nil
	})
	for i := 1; i <= 5; i++ {
		v, err := l.Get()
		if i < 3 && (!errors.Is(err, failure) || v != "") {
			t.Errorf("call %d: %q, %v; want \"\", %v", i, v, err, failure)
		}
		if i >= 3 && (err != nil || v != "ready") {
			t.Errorf("call %d: %q, %v; want ready, nil", i, v, err)
		}
	}
	if loads != 3 {
		t.Errorf("%d loads; want 3", loads)
	}
}

func TestLazySurvivesAPanic(t *testing.T) {
	first := true
	l := NewLazy(func() (int, error) {
		if first {
			first = false
			panic("first load")
		}
		return 7, nil
	})
	func() {
		defer func() { _ = recover() }()
		_, _ = l.Get()
	}()
	within(t, "Get after a load that panicked", func() {
		if v, err := l.Get(); v != 7 || err != nil {
			t.Errorf("Get = %d, %v; want 7, nil", v, err)
		}
	})
}

func TestLimitsKeepEveryUpdate(t *testing.T) {
	var l Limits
	if n := len(l.Snapshot()); n != 0 {
		t.Errorf("the zero value has %d limits; want 0", n)
	}
	const goroutines, updates = 8, 200
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			for range updates {
				l.Update(func(m map[string]int) {
					m["total"]++
					m[fmt.Sprint(g)]++
				})
			}
		})
	}
	wg.Wait()
	if got := l.Snapshot()["total"]; got != goroutines*updates {
		t.Errorf("total = %d; want %d", got, goroutines*updates)
	}
}

func TestLimitsSnapshotNeverChanges(t *testing.T) {
	var l Limits
	l.Update(func(m map[string]int) { m["a"] = 1 })
	before := l.Snapshot()
	want := maps.Clone(before)
	var wg sync.WaitGroup
	wg.Go(func() { l.Update(func(m map[string]int) { m["a"], m["b"] = 2, 2 }) })
	for range 100 {
		if !maps.Equal(before, want) {
			t.Fatalf("an old snapshot changed to %v", before)
		}
	}
	wg.Wait()
	if !maps.Equal(before, want) {
		t.Errorf("an old snapshot changed to %v", before)
	}
}

func TestLimitsReadersDoNotWait(t *testing.T) {
	var l Limits
	within(t, "Snapshot during an Update", func() {
		l.Update(func(map[string]int) {
			done := make(chan struct{})
			go func() { l.Snapshot(); close(done) }()
			<-done
		})
	})
}
