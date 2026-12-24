package jobqueue

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestAllJobsProcessed(t *testing.T) {
	p := New(4)

	var count atomic.Int64
	const n = 100
	for i := range n {
		err := p.Submit(context.Background(), func(ctx context.Context) error {
			count.Add(1)
			return nil
		})
		if err != nil {
			t.Fatalf("Submit %d: %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if got := count.Load(); got != n {
		t.Fatalf("processed %d jobs; want %d", got, n)
	}
	if errs := p.Errors(); len(errs) != 0 {
		t.Fatalf("Errors() = %v; want none", errs)
	}
}

func TestErrorsCollected(t *testing.T) {
	p := New(2)

	errBoom := errors.New("boom")
	const n = 10
	for i := range n {
		if err := p.Submit(context.Background(), func(ctx context.Context) error {
			return errBoom
		}); err != nil {
			t.Fatalf("Submit %d: %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	errs := p.Errors()
	if len(errs) != n {
		t.Fatalf("Errors() has %d entries; want %d", len(errs), n)
	}
	for i, err := range errs {
		if !errors.Is(err, errBoom) {
			t.Fatalf("Errors()[%d] = %v; want boom", i, err)
		}
	}
}

func TestGracefulDrain(t *testing.T) {
	p := New(2)

	var completed atomic.Int64
	const n = 10
	for i := range n {
		err := p.Submit(context.Background(), func(ctx context.Context) error {
			time.Sleep(20 * time.Millisecond)
			completed.Add(1)
			return nil
		})
		if err != nil {
			t.Fatalf("Submit %d: %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	// Structural guarantee, no timing involved: once Shutdown returns nil,
	// every queued job must have run to completion.
	if got := completed.Load(); got != n {
		t.Fatalf("Shutdown returned before draining: completed %d; want %d", got, n)
	}
}

func TestShutdownTimeout(t *testing.T) {
	p := New(1)

	started := make(chan struct{})
	if err := p.Submit(context.Background(), func(ctx context.Context) error {
		close(started)
		time.Sleep(500 * time.Millisecond)
		return nil
	}); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown = %v; want context.DeadlineExceeded", err)
	}
}

func TestPanicRecovery(t *testing.T) {
	p := New(1)

	if err := p.Submit(context.Background(), func(ctx context.Context) error {
		panic("kaboom")
	}); err != nil {
		t.Fatalf("Submit panicking job: %v", err)
	}

	var ran atomic.Bool
	if err := p.Submit(context.Background(), func(ctx context.Context) error {
		ran.Store(true)
		return nil
	}); err != nil {
		t.Fatalf("Submit after panicking job: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if !ran.Load() {
		t.Fatal("pool did not survive a panicking job: later job never ran")
	}
	errs := p.Errors()
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "kaboom") {
		t.Fatalf("Errors() = %v; want one error mentioning the panic", errs)
	}
}

func TestSubmitAfterShutdown(t *testing.T) {
	p := New(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	err := p.Submit(context.Background(), func(ctx context.Context) error { return nil })
	if !errors.Is(err, ErrPoolShutdown) {
		t.Fatalf("Submit after Shutdown = %v; want ErrPoolShutdown", err)
	}
}

func TestSubmitBlocksWhenFull(t *testing.T) {
	// Queue capacity equals the worker count (1), so after one running job
	// and one queued job the next Submit must block.
	p := New(1)

	release := make(chan struct{})
	entered := make(chan struct{})
	if err := p.Submit(context.Background(), func(ctx context.Context) error {
		close(entered)
		<-release
		return nil
	}); err != nil {
		t.Fatalf("Submit blocking job: %v", err)
	}
	<-entered

	noop := func(ctx context.Context) error { return nil }
	if err := p.Submit(context.Background(), noop); err != nil {
		t.Fatalf("Submit queued job: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := p.Submit(ctx, noop); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Submit on full pool = %v; want context.DeadlineExceeded", err)
	}

	close(release)
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	if err := p.Shutdown(shutCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestConcurrentSubmitAndShutdown(t *testing.T) {
	p := New(8)

	var processed, accepted atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			// Submit until rejected, so that Shutdown always meets submitters.
			for {
				err := p.Submit(context.Background(), func(ctx context.Context) error {
					processed.Add(1)
					return nil
				})
				if err != nil {
					if !errors.Is(err, ErrPoolShutdown) {
						t.Errorf("Submit: %v", err)
					}
					return
				}
				accepted.Add(1)
			}
		})
	}

	shutdownDone := make(chan error, 1)
	go func() {
		time.Sleep(5 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownDone <- p.Shutdown(ctx)
	}()

	wg.Wait()
	if err := <-shutdownDone; err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	// Every accepted job must have been processed during the drain, and no
	// rejected job may have run.
	if got, want := processed.Load(), accepted.Load(); got != want {
		t.Fatalf("processed %d jobs; Submit accepted %d", got, want)
	}
	// A second Shutdown must be safe and report the already-drained pool.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("second Shutdown: %v", err)
	}
}

func TestNoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()

	p := New(4)
	for i := range 20 {
		if err := p.Submit(context.Background(), func(ctx context.Context) error {
			return nil
		}); err != nil {
			t.Fatalf("Submit %d: %v", i, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutines leaked: before=%d after=%d", before, after)
	}
}

// mustSubmit submits job to a pool that is expected to accept it.
func mustSubmit(t *testing.T, p *Pool, job Job) {
	t.Helper()
	if err := p.Submit(t.Context(), job); err != nil {
		t.Fatalf("Submit: %v", err)
	}
}

// Real time on purpose: synctest cannot detect goroutines blocked on a mutex.
func TestErrorWhileSubmitterBlocked(t *testing.T) {
	p := New(1)
	boom := errors.New("boom")
	started, release := make(chan struct{}), make(chan struct{})
	mustSubmit(t, p, func(context.Context) error { close(started); <-release; return boom })
	<-started
	mustSubmit(t, p, func(context.Context) error { return nil }) // fills the queue

	unblocked := make(chan struct{})
	go func() {
		defer close(unblocked)
		if err := p.Submit(context.Background(), func(context.Context) error { return nil }); err != nil {
			t.Errorf("Submit: %v", err)
		}
	}()
	time.Sleep(50 * time.Millisecond) // let the submitter block
	close(release)
	select {
	case <-unblocked:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock: Submit still blocked after a worker became free")
	}
	if err := p.Shutdown(t.Context()); err != nil {
		t.Errorf("Shutdown: %v", err)
	}
}

func TestBlockedSubmitRejectedOnShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1)
		release := make(chan struct{})
		block := func(context.Context) error { <-release; return nil }
		mustSubmit(t, p, block)
		synctest.Wait()
		mustSubmit(t, p, block)
		got := make(chan error, 1)
		go func() { got <- p.Submit(context.Background(), block) }()
		synctest.Wait()
		go func() { _ = p.Shutdown(context.Background()) }()
		synctest.Wait()
		if err := <-got; !errors.Is(err, ErrPoolShutdown) {
			t.Errorf("blocked Submit = %v; want ErrPoolShutdown", err)
		}
		close(release)
	})
}

func TestShutdownDeadlineCancelsJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1)
		saw, quit := make(chan struct{}), make(chan struct{})
		defer close(quit)
		mustSubmit(t, p, func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				close(saw)
			case <-quit:
			}
			return nil
		})
		synctest.Wait()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v; want context.DeadlineExceeded", err)
		}
		synctest.Wait()
		select {
		case <-saw:
		default:
			t.Error("job context was never cancelled")
		}
	})
}

func TestErrorsReturnsCopy(t *testing.T) {
	p := New(1)
	boom := errors.New("boom")
	mustSubmit(t, p, func(context.Context) error { return boom })
	if err := p.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if n := len(p.Errors()); n != 1 {
		t.Fatalf("Errors() has %d entries; want 1", n)
	}
	p.Errors()[0] = nil
	if p.Errors()[0] == nil {
		t.Error("Errors exposes the internal slice")
	}
}
