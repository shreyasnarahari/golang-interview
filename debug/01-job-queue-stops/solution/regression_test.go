package jobqueue

import (
	"errors"
	"testing"
	"time"
)

// The order of events is fixed: one job runs, one is queued, one submitter waits.
// Only then does the running job fail.
func TestAJobFailsWhileASubmitterWaits(t *testing.T) {
	p := New(1)
	release := make(chan struct{})
	_ = p.Submit(t.Context(), func() error { <-release; return errors.New("failed") })
	_ = p.Submit(t.Context(), func() error { return nil })
	submitted := make(chan struct{})
	go func() {
		_ = p.Submit(t.Context(), func() error { return nil })
		close(submitted)
	}()
	time.Sleep(20 * time.Millisecond) // until it waits
	close(release)
	select {
	case <-submitted:
		p.Shutdown()
	case <-time.After(3 * time.Second):
		t.Fatal("deadlock: the submitter still waits, although the worker is free")
	}
}
