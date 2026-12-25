package claims

import (
	"bytes"
	"context"
	"io"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

var globalChannel = make(chan int)

//go:noinline
func leakUnreachable() { go func() { <-make(chan int) }() }

//go:noinline
func leakReachable() { go func() { <-globalChannel }() }

// 2-concurrency/lifetimes/NOTES.md: the goroutineleak profile finds a goroutine
// that is blocked on something unreachable. It misses one that is blocked on a
// global channel.
func TestGoroutineLeakProfile(t *testing.T) {
	leakUnreachable()
	leakReachable()
	time.Sleep(10 * time.Millisecond)
	var buf bytes.Buffer
	if err := pprof.Lookup("goroutineleak").WriteTo(&buf, 1); err != nil {
		t.Fatal(err)
	}
	globalChannel <- 1
	if !strings.Contains(buf.String(), "claims.leakUnreachable") {
		t.Errorf("the leak on an unreachable channel is missing:\n%s", buf.String())
	}
	if strings.Contains(buf.String(), "claims.leakReachable") {
		t.Errorf("a goroutine blocked on a global channel is reported:\n%s", buf.String())
	}
}

// 2-concurrency/lifetimes/NOTES.md: runtime.Goexit runs the deferred calls, and
// recover returns nil in them.
func TestGoexitRunsDefersAndRecoverIsNil(t *testing.T) {
	result := make(chan any, 1)
	go func() {
		defer func() { result <- recover() }()
		runtime.Goexit()
	}()
	if v := <-result; v != nil {
		t.Errorf("recover = %v; want nil", v)
	}
}

// 2-concurrency/channels-select/NOTES.md: select evaluates the value of a send
// even if it chooses another case.
func TestSelectEvaluatesEverySendValue(t *testing.T) {
	evaluated := false
	value := func() int { evaluated = true; return 1 }
	ready := make(chan int, 1)
	ready <- 1
	select {
	case <-ready:
	case (chan int)(nil) <- value():
	}
	if !evaluated {
		t.Error("the value was not evaluated")
	}
}

// 2-concurrency/channels-select/NOTES.md: since Go 1.23, no old value can be
// received after Stop or Reset has returned, and the old way of draining blocks.
func TestStopLeavesNoOldTimerValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		time.Sleep(time.Minute)
		if !timer.Stop() {
			t.Error("Stop = false although nobody has received the value")
		}
		select {
		case <-timer.C:
			t.Error("received an old value after Stop")
		default:
		}
	})
}

// 2-concurrency/context/NOTES.md: the first event fixes the cause, WithoutCancel
// drops the deadline, and AfterFunc's stop does not wait for the function.
func TestContextClaims(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithTimeoutCause(t.Context(), time.Second, context.DeadlineExceeded)
		defer cancel()
		child, stop := context.WithTimeout(parent, time.Hour)
		defer stop()
		if d, _ := child.Deadline(); time.Until(d) != time.Second {
			t.Errorf("a longer timeout below a short one ends in %v; want 1s", time.Until(d))
		}
		if _, ok := context.WithoutCancel(parent).Deadline(); ok {
			t.Error("WithoutCancel keeps the deadline")
		}
		finished := false
		stopFunc := context.AfterFunc(parent, func() {
			time.Sleep(time.Minute)
			finished = true
		})
		time.Sleep(2 * time.Second)
		if stopFunc() || finished {
			t.Errorf("stop returned true, or waited for the function")
		}
		time.Sleep(time.Hour)
	})
}

// 2-concurrency/sync-atomics/NOTES.md: a waiting writer blocks new readers, and a
// waiter that has waited for more than 1 ms gets the mutex next.
func TestWaitingWriterBlocksReaders(t *testing.T) {
	out, err := goTest(t, `package claim

import ("sync"; "testing"; "time")

func TestClaim(t *testing.T) {
	var mu sync.RWMutex
	mu.RLock()
	if !mu.TryRLock() { t.Fatal("a second read lock is refused without a writer") }
	mu.RUnlock()
	go mu.Lock()
	time.Sleep(50 * time.Millisecond)
	if mu.TryRLock() { t.Error("a second read lock is granted while a writer waits") }
}
`)
	if err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

// 3-runtime/observability/NOTES.md: two CPU profiles at once do not work.
func TestOnlyOneCPUProfile(t *testing.T) {
	if err := pprof.StartCPUProfile(io.Discard); err != nil {
		t.Skipf("somebody else is profiling: %v", err)
	}
	defer pprof.StopCPUProfile()
	if err := pprof.StartCPUProfile(io.Discard); err == nil {
		t.Error("a second CPU profile has started")
	}
}
