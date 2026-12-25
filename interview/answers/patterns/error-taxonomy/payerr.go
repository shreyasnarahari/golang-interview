// Package payerr is the answer.
package payerr

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

// Kind says what a caller can do about an error.
type Kind int

const (
	Internal  Kind = iota // our mistake; somebody has to look at it
	Declined              // the customer has to do something
	Invalid               // the caller has sent nonsense
	Temporary             // the same request may succeed later
)

// Error is the error of all functions of this library.
type Error struct {
	Op    string // such as "charge"
	Kind  Kind
	Code  string        // such as "card_expired"
	After time.Duration // for Temporary: when to try again
	Err   error         // the cause, or nil
}

func (e *Error) Error() string {
	parts := []string{e.Op, e.Code}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

func (e *Error) Unwrap() error { return e.Err }

// Is lets a target with few fields match many errors.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Kind == e.Kind && (t.Code == "" || t.Code == e.Code) && (t.Op == "" || t.Op == e.Op)
}

// Public returns a text for the customer. It depends only on the Kind, so nothing can leak.
func (e *Error) Public() string {
	switch e.Kind {
	case Declined:
		return "The payment was declined. Please check your card or use another one."
	case Invalid:
		return "The request is not valid."
	case Temporary:
		return "The payment service is busy. Please try again in a moment."
	}
	return "Something went wrong on our side."
}

// KindOf returns the Kind of any error.
func KindOf(err error) Kind {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Kind
	}
	// net.Error, os.ErrDeadlineExceeded and context.DeadlineExceeded all have this method.
	if t, ok := errors.AsType[interface {
		error
		Timeout() bool
	}](err); ok && t.Timeout() {
		return Temporary
	}
	return Internal
}

// Status returns the HTTP status for an error, and how long the client should wait.
func Status(err error) (int, time.Duration) {
	if err == nil {
		return http.StatusOK, 0
	}
	switch KindOf(err) {
	case Declined:
		return http.StatusPaymentRequired, 0
	case Invalid:
		return http.StatusBadRequest, 0
	case Temporary:
		if e, ok := errors.AsType[*Error](err); ok {
			return http.StatusServiceUnavailable, e.After
		}
		return http.StatusServiceUnavailable, 0
	}
	return http.StatusInternalServerError, 0
}
