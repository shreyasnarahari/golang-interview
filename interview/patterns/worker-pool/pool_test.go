package pool

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func submit(t *testing.T, p *Pool, job func()) {
	t.Helper()
	if err := p.Submit(t.Context(), job); err != nil {
		t.Fatalf("Submit: %v", err)
	}
}

func TestWorkersAndQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(3, 2, nil)
		var now, most, done atomic.Int64
		job := func() {
			most.Store(max(most.Load(), now.Add(1)))
			time.Sleep(time.Second)
			now.Add(-1)
			done.Add(1)
		}
		begin := time.Now()
		for range 5 {
			submit(t, p, job)
			synctest.Wait()
		}
		if time.Since(begin) != 0 {
			t.Error("Submit blocks although there is room")
		}
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		defer cancel()
		if err := p.Submit(ctx, job); !errors.Is(err, context.DeadlineExceeded) || time.Since(begin) != 300*time.Millisecond {
			t.Errorf("Submit with a full queue = %v after %v; want DeadlineExceeded after 300ms", err, time.Since(begin))
		}
		submit(t, p, job) // waits for room
		if took := time.Since(begin); took != time.Second {
			t.Errorf("there was room after %v; want 1s", took)
		}
		p.Close()
		if done.Load() != 6 || most.Load() != 3 {
			t.Errorf("%d jobs were done, up to %d at once; want 6 and 3", done.Load(), most.Load())
		}
	})
}

func TestCloseWaitsForAcceptedJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1, 10, nil)
		var done atomic.Int64
		for range 4 {
			submit(t, p, func() { time.Sleep(time.Second); done.Add(1) })
		}
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				p.Close()
				if done.Load() != 4 {
					t.Errorf("Close returned after %d of 4 jobs", done.Load())
				}
			})
		}
		wg.Wait()
		if err := p.Submit(t.Context(), func() { t.Error("a job runs after Close") }); !errors.Is(err, ErrClosed) {
			t.Errorf("Submit after Close = %v; want ErrClosed", err)
		}
	})
}

// Somebody waits in Submit while another one closes.
func TestCloseWakesSubmit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1, 0, nil)
		submit(t, p, func() { time.Sleep(time.Minute) })
		result := make(chan error, 1)
		go func() { result <- p.Submit(context.Background(), func() { t.Error("ErrClosed, and the job runs") }) }()
		synctest.Wait()
		go p.Close()
		synctest.Wait()
		select {
		case err := <-result:
			if !errors.Is(err, ErrClosed) {
				t.Errorf("Submit = %v; want ErrClosed", err)
			}
		default:
			t.Error("Submit still waits after Close")
		}
		p.Close()
	})
}

func TestPanic(t *testing.T) {
	var got atomic.Value
	p := New(1, 1, func(v any) { got.Store(v) })
	var ran atomic.Bool
	submit(t, p, func() { panic("boom") })
	submit(t, p, func() { ran.Store(true) })
	p.Close()
	if got.Load() != "boom" || !ran.Load() {
		t.Errorf("onPanic got %v, and the next job ran: %t; want boom, true", got.Load(), ran.Load())
	}
}

// If Submit returns nil, the job runs. Otherwise it does not. Always.
func TestSubmitAgainstClose(t *testing.T) {
	for range 300 {
		p := New(2, 1, nil)
		var accepted, ran atomic.Int64
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for {
					if p.Submit(context.Background(), func() { ran.Add(1) }) != nil {
						return
					}
					accepted.Add(1)
				}
			})
		}
		p.Close()
		wg.Wait()
		if accepted.Load() != ran.Load() {
			t.Fatalf("%d jobs were accepted, and %d ran", accepted.Load(), ran.Load())
		}
	}
}
