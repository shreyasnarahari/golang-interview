// Package payerr has the errors of a payment library.
package payerr

import "time"

// Kind says what a caller can do about an error.
type Kind int

const (
	Internal  Kind = iota // our mistake; somebody has to look at it
	Declined              // the customer has to do something
	Invalid               // the caller has sent nonsense
	Temporary             // the same request may succeed later
)

// Error is the error of all functions of this library.
//
//  1. errors.Is(err, &Error{Kind: Declined}) finds every declined payment, and with a Code
//     only those with that code. A field that is zero in the target does not matter, except
//     for Kind.
//  2. errors.Is and errors.As find the cause as well.
//  3. Error() has the operation, the code and the cause. It is for the log.
//  4. Public() is for the customer. It never has anything from the cause.
type Error struct {
	Op    string // such as "charge"
	Kind  Kind
	Code  string        // such as "card_expired"
	After time.Duration // for Temporary: when to try again
	Err   error         // the cause, or nil
}

func (e *Error) Error() string {
	panic("TODO: implement Error")
}

func (e *Error) Public() string {
	panic("TODO: implement Public")
}

// KindOf returns the Kind of any error:
//
//   - that of the outermost *Error in it
//   - Temporary, if there is none, but the error says of itself that it is a timeout, or if
//     the time of a context is up
//   - otherwise Internal. A context that was cancelled is no reason to try again.
//
// KindOf must not be called with nil.
func KindOf(err error) Kind {
	panic("TODO: implement KindOf")
}

// Status returns the HTTP status for an error, and how long the client should wait. The time
// is that of the outermost *Error, for Temporary only.
//
//	Internal 500, Declined 402, Invalid 400, Temporary 503. nil is 200.
func Status(err error) (int, time.Duration) {
	panic("TODO: implement Status")
}
