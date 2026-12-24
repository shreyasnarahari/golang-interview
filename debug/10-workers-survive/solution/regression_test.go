package dispatch

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestWorkersEndWithTheContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // fails if a worker is left at the end
		ctx, cancel := context.WithCancel(t.Context())
		p := Start(ctx, 3, 10)
		cancel()
		synctest.Wait()
		if p.Submit(func() {}) {
			t.Error("a job was accepted after the end")
		}
	})
}

func TestSubmitAfterStop(t *testing.T) {
	p := Start(t.Context(), 1, 1)
	p.Stop()
	if p.Submit(func() {}) {
		t.Error("a job was accepted after Stop")
	}
	p.Stop()
}
