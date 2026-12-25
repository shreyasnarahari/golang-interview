package payerr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

var (
	errSecret = errors.New("dial tcp 10.0.0.7:443: password=hunter2")
	expired   = &Error{Op: "charge", Kind: Declined, Code: "card_expired", Err: errSecret}
	busy      = &Error{Op: "charge", Kind: Temporary, Code: "bank_busy", After: 3 * time.Second, Err: io.ErrUnexpectedEOF}
)

func TestIsAndAs(t *testing.T) {
	err := fmt.Errorf("order 7: %w", expired)
	for _, tt := range []struct {
		target error
		want   bool
	}{
		{&Error{Kind: Declined}, true},
		{&Error{Kind: Declined, Code: "card_expired"}, true},
		{&Error{Kind: Declined, Op: "charge"}, true},
		{&Error{Kind: Declined, Code: "no_money"}, false},
		{&Error{Kind: Declined, Op: "refund"}, false},
		{&Error{Kind: Temporary}, false},
		{&Error{}, false}, // Internal, and that is not what it is
		{&Error{Code: "card_expired"}, false},
		{errSecret, true},
		{io.EOF, false},
		{expired, true},
	} {
		if got := errors.Is(err, tt.target); got != tt.want {
			t.Errorf("errors.Is(err, %+v) = %t; want %t", tt.target, got, tt.want)
		}
	}
	if e, ok := errors.AsType[*Error](err); !ok || e != expired {
		t.Error("errors.AsType does not find the *Error")
	}
}

func TestTexts(t *testing.T) {
	for _, want := range []string{"charge", "card_expired", "hunter2"} {
		if s := expired.Error(); !strings.Contains(s, want) {
			t.Errorf("Error() = %q; want it to contain %s, because it is for the log", s, want)
		}
	}
	if s := (&Error{Op: "refund", Kind: Invalid, Code: "no_amount"}).Error(); strings.Contains(s, "nil") || strings.HasSuffix(s, ": ") {
		t.Errorf("without a cause, Error() = %q", s)
	}
	seen := make(map[string]bool)
	for _, k := range []Kind{Internal, Declined, Invalid, Temporary} {
		e := &Error{Op: "charge", Kind: k, Code: "x", Err: errSecret}
		s := e.Public()
		if s == "" || strings.Contains(s, "10.0.0.7") || strings.Contains(s, "hunter2") {
			t.Errorf("Public() = %q; want a text without anything from the cause", s)
		}
		seen[s] = true
	}
	if len(seen) != 4 {
		t.Errorf("four kinds have only %d different public texts", len(seen))
	}
}

func TestKindAndStatus(t *testing.T) {
	timeout := &net.OpError{Op: "read", Err: os.ErrDeadlineExceeded}
	for _, tt := range []struct {
		err    error
		kind   Kind
		status int
		after  time.Duration
	}{
		{expired, Declined, 402, 0},
		{fmt.Errorf("a: %w", fmt.Errorf("b: %w", busy)), Temporary, 503, 3 * time.Second},
		{errors.Join(errors.New("x"), busy), Temporary, 503, 3 * time.Second},
		{&Error{Kind: Invalid, After: time.Hour}, Invalid, 400, 0},
		{&Error{Kind: Internal, Err: busy}, Internal, 500, 0}, // the outermost one counts
		{errors.New("surprise"), Internal, 500, 0},
		{fmt.Errorf("bank: %w", timeout), Temporary, 503, 0},
		{fmt.Errorf("bank: %w", context.DeadlineExceeded), Temporary, 503, 0},
		{fmt.Errorf("bank: %w", context.Canceled), Internal, 500, 0},
	} {
		if got := KindOf(tt.err); got != tt.kind {
			t.Errorf("KindOf(%v) = %v; want %v", tt.err, got, tt.kind)
		}
		if status, after := Status(tt.err); status != tt.status || after != tt.after {
			t.Errorf("Status(%v) = %d, %v; want %d, %v", tt.err, status, after, tt.status, tt.after)
		}
	}
	if status, _ := Status(nil); status != 200 {
		t.Errorf("Status(nil) = %d; want 200", status)
	}
}
