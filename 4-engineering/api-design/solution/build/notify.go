// Package notify is the reference solution: version 1.3, which breaks no client of 1.0.
package notify

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

// Message is what a Sender gets. It has no new field and never will have one: clients create
// it without names and use it as a key.
type Message struct {
	To, Text string
}

// Sender brings a message on its way. It has no new method, because every client has a type
// of its own that would lack it. See ContextSender.
type Sender interface {
	Send(Message) error
}

// ErrRejected says that the message will never be accepted.
var ErrRejected = errors.New("notify: rejected")

// Notifier sends messages with a Sender. Several goroutines may use it at the same time, if
// the Sender allows that.
type Notifier struct {
	sender  Sender
	options Options
	sent    atomic.Int64
}

// New returns a Notifier that uses s. It is NewWithOptions without options.
//
// It has no variadic parameter for options. Calls would still compile, but the type of the
// function would be another one, and clients assign it to variables. And calls
// of it are not meant to be inlined, because it is not out of date: for most clients, it is
// the better name.
func New(s Sender) *Notifier {
	return NewWithOptions(s, Options{})
}

// Notify sends text to somebody. It cannot be interrupted, and returns the error of the
// Sender as it is.
//
// Deprecated: Use [Notifier.NotifyContext], which ends with its context, and says more when
// it fails. This is not a simple replacement, because the error has another type.
func (n *Notifier) Notify(to, text string) error {
	err := n.NotifyContext(context.Background(), to, text)
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Err // some clients compare with ==
	}
	return err
}

// Sent returns how many messages were sent.
func (n *Notifier) Sent() int { return int(n.sent.Load()) }

// ContextSender is a Sender that can stop when a context ends. A Notifier finds out by
// itself whether its Sender is one.
type ContextSender interface {
	Sender
	SendContext(ctx context.Context, m Message) error
}

// NotifyContext sends text to somebody. If it fails, the error is an *Error.
//
// If ctx ends and the Sender is not a ContextSender, the Sender still runs for a while, and
// the message may arrive after all.
func (n *Notifier) NotifyContext(ctx context.Context, to, text string) error {
	m := Message{to, text}
	for attempts := 0; ; {
		if ctx.Err() != nil {
			return &Error{to, attempts, context.Cause(ctx)}
		}
		err := n.send(ctx, m)
		attempts++
		if err == nil {
			n.sent.Add(1)
			return nil
		}
		if errors.Is(err, ErrRejected) || attempts > n.options.Retries || ctx.Err() != nil {
			return &Error{to, attempts, err}
		}
		select {
		case <-ctx.Done():
		case <-time.After(n.options.Backoff):
		}
	}
}

// send makes one attempt.
func (n *Notifier) send(ctx context.Context, m Message) error {
	if s, ok := n.sender.(ContextSender); ok {
		return s.SendContext(ctx, m)
	}
	if ctx.Done() == nil { // never ends, so there is no need for a goroutine
		return n.sender.Send(m)
	}
	result := make(chan error, 1) // nobody may be there any more to receive it
	go func() { result <- n.sender.Send(m) }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// Options change what a Notifier does. The zero value changes nothing, and that has to stay
// true for every field that is added.
type Options struct {
	Retries int           // how often to try again
	Backoff time.Duration // the pause before that
}

// NewWithOptions returns a Notifier that uses s.
func NewWithOptions(s Sender, o Options) *Notifier {
	return &Notifier{sender: s, options: o}
}

// Error says which message could not be sent.
type Error struct {
	To       string
	Attempts int   // calls of the Sender
	Err      error // of the last attempt, or the cause of the context
}

func (e *Error) Error() string {
	return fmt.Sprintf("notify: message to %s failed after %d attempts: %v", e.To, e.Attempts, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }
