package drill

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestFindUser(t *testing.T) {
	if name, err := FindUser(7, func(int) (string, error) { return "ann", nil }); name != "ann" || err != nil {
		t.Errorf("FindUser = %q, %v; want ann, nil", name, err)
	}
	for _, tt := range []struct{ cause, matches error }{
		{errNoRows, ErrNotFound},
		{fmt.Errorf("query: %w", errNoRows), ErrNotFound},
		{errConnection, nil},
		{context.Canceled, context.Canceled},
		{fmt.Errorf("read: %w", context.DeadlineExceeded), context.DeadlineExceeded},
	} {
		_, err := FindUser(7, func(int) (string, error) { return "", tt.cause })
		if err == nil {
			t.Fatalf("cause %q: no error", tt.cause)
		}
		for _, target := range []error{ErrNotFound, context.Canceled, context.DeadlineExceeded, errNoRows, errConnection} {
			if got := errors.Is(err, target); got != (target == tt.matches) {
				t.Errorf("cause %q: errors.Is(err, %q) = %v; want %v", tt.cause, target, got, !got)
			}
		}
		for _, part := range []string{"find user", "7", tt.cause.Error()} {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("cause %q: the message %q lacks %q", tt.cause, err, part)
			}
		}
	}
}

func TestRetryAfter(t *testing.T) {
	limit := &RateLimitError{3 * time.Second}
	for name, err := range map[string]error{
		"direct":  limit,
		"wrapped": fmt.Errorf("call: %w", fmt.Errorf("again: %w", limit)),
		"joined":  errors.Join(errors.New("x"), fmt.Errorf("y: %w", limit)),
	} {
		if d, ok := RetryAfter(err); d != 3*time.Second || !ok {
			t.Errorf("%s: %v, %v; want 3s, true", name, d, ok)
		}
	}
	for _, err := range []error{nil, errors.New("x")} {
		if d, ok := RetryAfter(err); d != 0 || ok {
			t.Errorf("RetryAfter(%v) = %v, %v; want 0, false", err, d, ok)
		}
	}
}

type file struct {
	strings.Builder
	writeErr, closeErr error
	closed             int
}

func (f *file) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return f.Builder.Write(p)
}
func (f *file) Close() error { f.closed++; return f.closeErr }

func TestWriteAll(t *testing.T) {
	full, late := errors.New("disk full"), errors.New("lost on close")
	for _, f := range []*file{{}, {writeErr: full}, {closeErr: late}, {writeErr: full, closeErr: late}} {
		err := WriteAll(func() (io.WriteCloser, error) { return f, nil }, []byte("data"))
		if (err == nil) != (f.writeErr == nil && f.closeErr == nil) ||
			f.writeErr != nil && !errors.Is(err, f.writeErr) || f.closeErr != nil && !errors.Is(err, f.closeErr) {
			t.Errorf("write: %v, close: %v; WriteAll = %v", f.writeErr, f.closeErr, err)
		}
		if f.closed != 1 {
			t.Errorf("the file was closed %d times; want 1", f.closed)
		}
		if f.writeErr == nil && f.String() != "data" {
			t.Errorf("the file contains %q", f.String())
		}
	}
	if err := WriteAll(func() (io.WriteCloser, error) { return nil, full }, nil); !errors.Is(err, full) {
		t.Errorf("create failed, and WriteAll = %v", err)
	}
}

func TestGuardReturnsBothErrors(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	fails := func(err error) func() error { return func() error { return err } }
	if err := Guard(fails(nil), fails(nil)); err != nil {
		t.Errorf("Guard = %v; want nil", err)
	}
	if err := Guard(fails(a), fails(b)); !errors.Is(err, a) || !errors.Is(err, b) {
		t.Errorf("Guard = %v; want both errors", err)
	}
}

func explode() error { panic(&RateLimitError{time.Second}) }

func TestGuardLetsAPanicPass(t *testing.T) {
	cleaned := false
	var stack string
	defer func() {
		v := recover()
		if e, ok := v.(*RateLimitError); !ok || e.RetryAfter != time.Second {
			t.Errorf("recovered %v (%T); want the original value", v, v)
		}
		if !cleaned {
			t.Error("cleanup did not run")
		}
		if !strings.Contains(stack, "explode") {
			t.Errorf("the place of the panic is not on the stack any more:\n%s", stack)
		}
	}()
	// This runs after Guard's own deferred functions, and still during the first panic.
	defer func() { stack = string(debug.Stack()) }()
	_ = Guard(explode, func() error { cleaned = true; return nil })
}

func TestGuardDuringGoexit(t *testing.T) {
	cleaned := make(chan bool, 1)
	go func() {
		_ = Guard(func() error { runtime.Goexit(); return nil }, func() error { cleaned <- true; return nil })
	}()
	select {
	case <-cleaned:
	case <-time.After(2 * time.Second):
		t.Error("cleanup did not run")
	}
}
