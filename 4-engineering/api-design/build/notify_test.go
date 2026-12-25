package notify_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	notify "golang-interview/4-engineering/api-design/build"
)

// plain is a Sender that knows nothing about contexts.
type plain func(m notify.Message) error

func (f plain) Send(m notify.Message) error { return f(m) }

// modern is a ContextSender.
type modern func(ctx context.Context, m notify.Message) error

func (f modern) Send(notify.Message) error { return errors.New("the wrong method was called") }
func (f modern) SendContext(ctx context.Context, m notify.Message) error {
	return f(ctx, m)
}

func wantError(t *testing.T, err error, attempts int, cause error) {
	t.Helper()
	e, ok := errors.AsType[*notify.Error](err)
	if !ok {
		t.Fatalf("NotifyContext = %v (%T); want an *Error", err, err)
	}
	if e.To != "ann" || e.Attempts != attempts || !errors.Is(err, cause) {
		t.Errorf("NotifyContext = %+v; want To ann, %d attempts, and the cause %v", *e, attempts, cause)
	}
	if s := err.Error(); !strings.Contains(s, "ann") || !strings.Contains(s, cause.Error()) {
		t.Errorf("the text is %q; want to read who and why", s)
	}
}

// Requirement 3.
func TestContextEndsAPlainSender(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // fails if a goroutine stays behind for ever
		n := notify.New(plain(func(notify.Message) error {
			time.Sleep(time.Hour) // hangs, and comes back some day
			return nil
		}))
		tired := errors.New("tired")
		ctx, cancel := context.WithTimeoutCause(t.Context(), time.Second, tired)
		defer cancel()
		begin := time.Now()
		wantError(t, n.NotifyContext(ctx, "ann", "hello"), 1, tired)
		if took := time.Since(begin); took != time.Second {
			t.Errorf("NotifyContext returned after %v; the context ended after 1s", took)
		}
		time.Sleep(2 * time.Hour)
	})
}

func TestContextReachesTheSender(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(t.Context(), key{}, "value")
	n := notify.New(modern(func(ctx context.Context, m notify.Message) error {
		if ctx.Value(key{}) != "value" || m != (notify.Message{To: "ann", Text: "hello"}) {
			t.Errorf("SendContext got the value %v and %v", ctx.Value(key{}), m)
		}
		return nil
	}))
	if err := n.NotifyContext(ctx, "ann", "hello"); err != nil {
		t.Error(err)
	}
	if n.Sent() != 1 {
		t.Errorf("Sent() = %d; want 1", n.Sent())
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	n = notify.New(plain(func(notify.Message) error {
		t.Error("a message was sent although the context had ended before")
		return nil
	}))
	wantError(t, n.NotifyContext(done, "ann", "hello"), 0, context.Canceled)
}

// Requirement 4.
func TestConcurrentUse(t *testing.T) {
	n := notify.New(plain(func(notify.Message) error { return nil }))
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { _ = n.Notify("ann", "hello") })
		wg.Go(func() { _ = n.NotifyContext(t.Context(), "ann", "hello") })
		wg.Go(func() { n.Sent() })
	}
	wg.Wait()
	if n.Sent() != 100 {
		t.Errorf("Sent() = %d; want 100", n.Sent())
	}
}

// Requirement 5.
func TestRetries(t *testing.T) {
	busy := errors.New("busy")
	for name, tt := range map[string]struct {
		options  notify.Options
		errs     []error // of the attempts; nil after that
		attempts int
		took     time.Duration
		want     error
	}{
		"at once":           {notify.Options{Retries: 3, Backoff: time.Second}, nil, 1, 0, nil},
		"second time":       {notify.Options{Retries: 3, Backoff: time.Second}, []error{busy}, 2, time.Second, nil},
		"never":             {notify.Options{Retries: 3, Backoff: time.Second}, []error{busy, busy, busy, busy}, 4, 3 * time.Second, busy},
		"rejected":          {notify.Options{Retries: 3, Backoff: time.Second}, []error{notify.ErrRejected}, 1, 0, notify.ErrRejected},
		"busy, rejected":    {notify.Options{Retries: 3, Backoff: time.Second}, []error{busy, notify.ErrRejected}, 2, time.Second, notify.ErrRejected},
		"zero options":      {notify.Options{}, []error{busy}, 1, 0, busy},
		"without a pause":   {notify.Options{Retries: 1}, []error{busy}, 2, 0, nil},
		"context ends":      {notify.Options{Retries: 100, Backoff: time.Second}, slices(busy, 100), 6, 5500 * time.Millisecond, context.DeadlineExceeded},
		"rejected, wrapped": {notify.Options{Retries: 3, Backoff: time.Second}, []error{wrapped{notify.ErrRejected}}, 1, 0, notify.ErrRejected},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				n := notify.NewWithOptions(plain(func(notify.Message) error {
					attempts++
					if attempts <= len(tt.errs) {
						return tt.errs[attempts-1]
					}
					return nil
				}), tt.options)
				ctx, cancel := context.WithTimeout(t.Context(), 5500*time.Millisecond)
				defer cancel()
				begin := time.Now()
				err := n.NotifyContext(ctx, "ann", "hello")
				if attempts != tt.attempts || time.Since(begin) != tt.took {
					t.Errorf("%d attempts in %v; want %d in %v", attempts, time.Since(begin), tt.attempts, tt.took)
				}
				if tt.want != nil {
					wantError(t, err, tt.attempts, tt.want)
				} else if err != nil || n.Sent() != 1 {
					t.Errorf("NotifyContext = %v, Sent() = %d; want nil and 1: a message counts once, however often it was tried", err, n.Sent())
				}
			})
		})
	}
}

func slices(err error, n int) []error {
	errs := make([]error, n)
	for i := range errs {
		errs[i] = err
	}
	return errs
}

type wrapped struct{ err error }

func (w wrapped) Error() string { return "gateway: " + w.err.Error() }
func (w wrapped) Unwrap() error { return w.err }

// Whoever asks for retries wants them from the old method too.
func TestRetriesWithNotify(t *testing.T) {
	var calls atomic.Int64
	busy := errors.New("busy")
	n := notify.NewWithOptions(plain(func(notify.Message) error {
		if calls.Add(1) < 3 {
			return busy
		}
		return notify.ErrRejected
	}), notify.Options{Retries: 5})
	if err := n.Notify("ann", "hello"); err != notify.ErrRejected || calls.Load() != 3 {
		t.Errorf("Notify = %v after %d calls; want ErrRejected itself after 3", err, calls.Load())
	}
}

// Example is documentation that cannot be out of date: go test runs it, and pkg.go.dev
// shows it.
func ExampleNotifier_NotifyContext() {
	gateway := plain(func(notify.Message) error { return notify.ErrRejected })
	n := notify.New(gateway)
	err := n.NotifyContext(context.Background(), "ann", "Dinner is ready.")
	if e, ok := errors.AsType[*notify.Error](err); ok {
		fmt.Println("not sent to", e.To)
	}
	// Output: not sent to ann
}
