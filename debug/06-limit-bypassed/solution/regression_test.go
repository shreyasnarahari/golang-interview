package limiter

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestEvictionGivesNoExtraRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(5, time.Minute)
		for range 5 {
			l.Allow("client")
		}
		time.Sleep(6 * time.Second) // half a request comes back
		l.EvictIdle(time.Second)
		if l.Allow("client") {
			t.Error("a client got a new quota because it was idle for a moment")
		}
	})
}
