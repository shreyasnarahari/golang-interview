package slowtrace

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The tests use real time, because the runtime records real events. A slow request
// takes three times the threshold.
const threshold = 20 * time.Millisecond

func slow() { time.Sleep(3 * threshold) }
func fast() {}

// box collects what is saved.
type box struct {
	mu     sync.Mutex
	names  []string
	traces [][]byte
}

func (b *box) save(name string, trace []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.names = append(b.names, name)
	b.traces = append(b.traces, trace)
}

func start(t *testing.T, interval time.Duration, save func(string, []byte)) *Recorder {
	t.Helper()
	r, err := New(Options{Threshold: threshold, Interval: interval, Window: time.Second, Save: save})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
}

func Test1DoCallsF(t *testing.T) {
	r := start(t, time.Hour, func(string, []byte) {})
	calls := 0
	r.Do("x", func() { calls++ })
	if calls != 1 {
		t.Errorf("f was called %d times; want 1", calls)
	}
	defer func() {
		if v := recover(); v != "boom" {
			t.Errorf("recovered %v; want boom", v)
		}
	}()
	r.Do("x", func() { slow(); panic("boom") })
}

func Test2SlowRequestsAreSaved(t *testing.T) {
	var b box
	r := start(t, time.Hour, b.save)
	r.Do("quick-1", fast)
	r.Do("checkout-7f3", slow)
	r.Close()
	if len(b.names) != 1 || b.names[0] != "checkout-7f3" {
		t.Fatalf("saved %q; want checkout-7f3", b.names)
	}
	if got := b.traces[0]; !bytes.HasPrefix(got, []byte("go 1.")) || !bytes.Contains(got, []byte("checkout-7f3")) {
		t.Errorf("the saved %d bytes are not a trace that names the request", len(got))
	}
}

func Test3AtMostOnePerInterval(t *testing.T) {
	var b box
	const interval = 10 * threshold
	r := start(t, interval, b.save)
	var wg sync.WaitGroup
	for i := range 20 { // they end shortly after one another
		wg.Go(func() { r.Do("together", func() { time.Sleep(3*threshold + time.Duration(i)*time.Millisecond) }) })
	}
	wg.Wait()
	r.Do("too soon", slow)
	time.Sleep(interval)
	r.Do("later", slow)
	r.Close()
	if len(b.names) != 2 || b.names[0] != "together" || b.names[1] != "later" {
		t.Errorf("saved %q; want one of the first 20, and the last one", b.names)
	}
}

func Test4SavingDoesNotDelayRequests(t *testing.T) {
	release := make(chan struct{})
	var running, overlaps atomic.Int32
	r := start(t, time.Nanosecond, func(string, []byte) {
		if running.Add(1) > 1 {
			overlaps.Add(1)
		}
		<-release
		running.Add(-1)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 3 {
			r.Do("x", slow)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("a request waits for Save")
	}
	time.Sleep(threshold)
	close(release)
	r.Close()
	if n := overlaps.Load(); n > 0 {
		t.Errorf("%d calls of Save overlapped", n)
	}
}

func Test5CloseWaitsAndTurnsOff(t *testing.T) {
	var saved atomic.Int32
	save := func(string, []byte) {
		time.Sleep(2 * threshold)
		saved.Add(1)
	}
	r := start(t, time.Nanosecond, save)
	r.Do("x", slow)
	r.Close()
	if saved.Load() != 1 {
		t.Error("Close returned while Save was running")
	}
	called := false
	r.Do("late", func() { slow(); called = true })
	r.Close()
	if !called || saved.Load() != 1 {
		t.Errorf("after Close: f was called: %v, recordings: %d; want true and 1", called, saved.Load())
	}
	start(t, time.Hour, save) // the runtime allows only one, so the first must be off
}
