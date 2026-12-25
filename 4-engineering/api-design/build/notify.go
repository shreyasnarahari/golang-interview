// Package notify sends short messages to people. Version 1.0 is published, and strangers use
// it: see the clients in clients_test.go. You add three things that were asked for. All old
// clients still have to compile, and to behave as before.
//
// From version 1.0:
//
//  1. Notify calls Send once. It returns nil if Send does, and Send's own error otherwise,
//     not another one that contains it. Clients compare it with ==.
//  2. Sent counts the messages that were sent without an error.
//
// New in 1.1, because clients hang when a gateway does:
//
//  3. NotifyContext returns as soon as ctx ends, also if the Sender knows nothing about
//     contexts. A Sender that is a ContextSender gets the context.
//  4. A Notifier may be used by several goroutines at the same time.
//
// New in 1.2, because gateways fail for a moment:
//
//  5. A Notifier from NewWithOptions tries again up to Options.Retries times, and waits
//     Options.Backoff before each time. It does not try again after ErrRejected, nor after
//     the context has ended. The zero Options mean the same as New.
//
// New in 1.3, because "it failed" is not enough in a log:
//
//  6. NotifyContext returns an *Error, which says to whom the message was going and how
//     often it was tried. errors.Is still finds the cause, and the cause of the context if
//     that was the reason.
package notify

import (
	"context"
	"errors"
	"time"
)

// Message is what a Sender gets.
type Message struct {
	To, Text string
}

// Sender brings a message on its way.
type Sender interface {
	Send(Message) error
}

// ErrRejected says that the message will never be accepted.
var ErrRejected = errors.New("notify: rejected")

// Notifier sends messages with a Sender.
type Notifier struct {
	sender Sender
	sent   int
}

// New returns a Notifier that uses s.
func New(s Sender) *Notifier {
	return &Notifier{sender: s}
}

// Notify sends text to somebody.
func (n *Notifier) Notify(to, text string) error {
	err := n.sender.Send(Message{to, text})
	if err == nil {
		n.sent++
	}
	return err
}

// Sent returns how many messages were sent.
func (n *Notifier) Sent() int { return n.sent }

// ContextSender is a Sender that can stop when a context ends.
type ContextSender interface {
	Sender
	SendContext(ctx context.Context, m Message) error
}

// NotifyContext sends text to somebody. If it fails, the error is an *Error.
func (n *Notifier) NotifyContext(ctx context.Context, to, text string) error {
	panic("TODO: implement NotifyContext")
}

// Options change what a Notifier does. The zero value changes nothing.
type Options struct {
	Retries int           // how often to try again
	Backoff time.Duration // the pause before that
}

// NewWithOptions returns a Notifier that uses s.
func NewWithOptions(s Sender, o Options) *Notifier {
	panic("TODO: implement NewWithOptions")
}

// Error says which message could not be sent.
type Error struct {
	To       string
	Attempts int   // calls of the Sender
	Err      error // of the last attempt, or the cause of the context
}

func (e *Error) Error() string {
	panic("TODO: implement Error.Error")
}
