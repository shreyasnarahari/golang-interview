package reminder_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	reminder "golang-interview/interview/patterns/testable-service"
)

// world is the database and the mail server. It notes what happens, in order.
type world struct {
	invoices []reminder.Invoice
	log      []string // "mail TO", "note ID"
	bodies   []string
	noted    []time.Time

	unpaid error            // of Unpaid
	mail   map[string]error // of Send, by address
	note   map[string]error // of Reminded, by ID
	onMail func()
}

func (w *world) Unpaid(context.Context) ([]reminder.Invoice, error) {
	return slices.Clone(w.invoices), w.unpaid
}

func (w *world) Reminded(_ context.Context, id string, at time.Time) error {
	w.log = append(w.log, "note "+id)
	w.noted = append(w.noted, at)
	return w.note[id]
}

func (w *world) Send(_ context.Context, to, subject, body string) error {
	w.log = append(w.log, "mail "+to)
	w.bodies = append(w.bodies, subject+"\n"+body)
	if w.onMail != nil {
		w.onMail()
	}
	return w.mail[to]
}

func (w *world) want(t *testing.T, log ...string) {
	t.Helper()
	if !slices.Equal(w.log, log) {
		t.Errorf("what happened was %q; want %q", w.log, log)
	}
}

const day = 24 * time.Hour

// overdue returns an invoice that was due some days ago.
func overdue(id string, days int) reminder.Invoice {
	return reminder.Invoice{ID: id, Email: id + "@x", Cents: 1000, Due: time.Now().Add(-time.Duration(days) * day)}
}

func TestWhoGetsAReminder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // time.Now does not move
		now := time.Now()
		for name, tt := range map[string]struct {
			due, last time.Time
			reminders int
			want      bool
		}{
			"never reminded":       {now.Add(-day), time.Time{}, 0, true},
			"not due yet":          {now.Add(time.Second), time.Time{}, 0, false},
			"due at this moment":   {now, time.Time{}, 0, false},
			"just overdue":         {now.Add(-1), time.Time{}, 0, true},
			"reminded a week ago":  {now.Add(-30 * day), now.Add(-7 * day), 1, true},
			"a moment less":        {now.Add(-30 * day), now.Add(-7*day + 1), 1, false},
			"the third one":        {now.Add(-30 * day), now.Add(-8 * day), 2, true},
			"there were three":     {now.Add(-90 * day), now.Add(-30 * day), 3, false},
			"there were even more": {now.Add(-90 * day), now.Add(-30 * day), 4, false},
		} {
			w := &world{invoices: []reminder.Invoice{{ID: "a", Email: "a@x", Due: tt.due, LastReminder: tt.last, Reminders: tt.reminders}}}
			if err := reminder.Run(t.Context(), w, w); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			if got := len(w.log) > 0; got != tt.want {
				t.Errorf("%s: a reminder was sent: %t; want %t", name, got, tt.want)
			}
		}
	})
}

func TestOrderAndContent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, c := overdue("a", 5), overdue("b", 50), overdue("c", 20)
		b.Cents = 1205
		w := &world{invoices: []reminder.Invoice{a, b, c}}
		if err := reminder.Run(t.Context(), w, w); err != nil {
			t.Fatal(err)
		}
		w.want(t, "mail b@x", "note b", "mail c@x", "note c", "mail a@x", "note a")
		if body := w.bodies[0]; !strings.Contains(body, "12.05 EUR") || !strings.Contains(body, "Invoice b ") {
			t.Errorf("the mail is %q; want the ID and 12.05 EUR", body)
		}
		if !w.noted[0].Equal(time.Now()) {
			t.Errorf("the time %v was noted; want %v", w.noted[0], time.Now())
		}
	})
}

func TestOneFailureDoesNotStopTheOthers(t *testing.T) {
	errMail, errNote := errors.New("no such mailbox"), errors.New("deadlock")
	w := &world{
		invoices: []reminder.Invoice{overdue("a", 9), overdue("b", 8), overdue("c", 7)},
		mail:     map[string]error{"a@x": errMail},
		note:     map[string]error{"b": errNote},
	}
	err := reminder.Run(t.Context(), w, w)
	if !errors.Is(err, errMail) || !errors.Is(err, errNote) {
		t.Errorf("Run = %v; want both errors", err)
	}
	w.want(t, "mail a@x", "mail b@x", "note b", "mail c@x", "note c") // a was not sent, and so not noted
}

func TestDatabaseIsDown(t *testing.T) {
	down := errors.New("down")
	w := &world{invoices: []reminder.Invoice{overdue("a", 9)}, unpaid: down}
	if err := reminder.Run(t.Context(), w, w); !errors.Is(err, down) {
		t.Errorf("Run = %v; want the error of the database", err)
	}
	w.want(t)
}

func TestContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	w := &world{invoices: []reminder.Invoice{overdue("a", 9), overdue("b", 8)}, onMail: cancel}
	if err := reminder.Run(ctx, w, w); !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v; want Canceled", err)
	}
	w.want(t, "mail a@x", "note a") // what was sent is still noted
}
