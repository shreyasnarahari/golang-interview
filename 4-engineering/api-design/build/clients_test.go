package notify_test

import (
	"errors"
	"testing"

	notify "golang-interview/4-engineering/api-design/build"
)

// These are the old clients. They were written against version 1.0, by people whom you do
// not know, and you cannot change them. If your version does not compile with them, no test
// in this directory runs.

// Client 1 has its own Sender, with the one method that there was.
type recorder struct {
	got []notify.Message
	err error
}

func (r *recorder) Send(m notify.Message) error {
	r.got = append(r.got, m)
	return r.err
}

// Client 2 creates messages without the names of the fields.
var greeting = notify.Message{"ann", "hello"}

// Client 3 remembers what it has seen, with messages as keys.
var seen = map[notify.Message]bool{greeting: true}

// Client 4 can be given another constructor for its tests.
var newNotifier func(notify.Sender) *notify.Notifier = notify.New

// Client 5 has a type of its own around the Notifier, with methods that it needs.
type metered struct {
	*notify.Notifier
	calls int
}

func (m *metered) Notify(to, text string) error {
	m.calls++
	return m.Notifier.Notify(to, text)
}

// Client 6 has an interface for the part that it uses.
type notifier interface {
	Notify(to, text string) error
	Sent() int
}

var _ notifier = (*notify.Notifier)(nil)
var _ notifier = (*metered)(nil)

func TestOldClients(t *testing.T) {
	r := new(recorder)
	m := &metered{Notifier: newNotifier(r)}
	if err := m.Notify("ann", "hello"); err != nil {
		t.Fatal(err)
	}
	if len(r.got) != 1 || !seen[r.got[0]] || m.calls != 1 || m.Sent() != 1 {
		t.Errorf("the Sender got %v, and Sent() = %d; want one message %v", r.got, m.Sent(), greeting)
	}

	// Client 7 is from before errors.Is, and nobody maintains it.
	r.err = notify.ErrRejected
	switch err := m.Notify("ann", "again"); err {
	case notify.ErrRejected:
	default:
		t.Errorf("Notify = %v; want ErrRejected itself, because this client compares with ==", err)
	}

	// Client 8 has a Sender with its own errors, and wants them back.
	r.err = errors.New("line busy")
	r.got = nil
	if err := m.Notify("ann", "again"); err != r.err {
		t.Errorf("Notify = %v; want the error of the Sender itself", err)
	}
	if len(r.got) != 1 || m.Sent() != 1 {
		t.Errorf("after an error, Send was called %d times, and Sent() = %d; want 1 and 1", len(r.got), m.Sent())
	}
}
