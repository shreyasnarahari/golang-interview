package controller

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestShutdownEndsWaitingRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		c := New(1, 3, time.Second, func(context.Context, Request) error { return errors.New("down") })
		c.Start(ctx, 1)
		for range 5 {
			c.Enqueue(ctx, Request{Name: "pod"})
		}
		synctest.Wait()
		cancel()
		time.Sleep(time.Minute) // more than any backoff
		// The bubble fails the test if somebody is still blocked.
	})
}
