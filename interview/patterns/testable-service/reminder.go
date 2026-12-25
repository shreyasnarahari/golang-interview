// Package reminder reminds customers of invoices that they have not paid.
package reminder

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Invoice is an invoice that is due.
type Invoice struct {
	ID    string
	Email string
	Cents int64
	Due   time.Time

	Reminders    int       // sent so far
	LastReminder time.Time // zero if there was none
}

// Store is what the service needs from the database.
type Store interface {
	// Unpaid returns all invoices that are not paid, in any order.
	Unpaid(ctx context.Context) ([]Invoice, error)
	// Reminded notes that a reminder was sent.
	Reminded(ctx context.Context, id string, at time.Time) error
}

// Mailer is what the service needs from the mail server.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

const (
	maxReminders = 3
	pause        = 7 * 24 * time.Hour
)

// Run sends the reminders that are necessary now.
//
//  1. An invoice gets a reminder if it is overdue, if it has had fewer than three, and if the
//     last one was sent at least seven days ago.
//  2. The oldest invoice comes first.
//  3. The mail goes to the customer, and has the ID and the amount in it, such as 12.05 EUR.
//  4. Only when a mail was sent, Reminded is called, once, with the present time.
//  5. If something fails for one invoice, the others still get theirs. All errors are in the
//     result.
//  6. When ctx ends, no more mails are sent, and the error of ctx is in the result.
func Run(ctx context.Context, store Store, mailer Mailer) error {
	invoices, err := store.Unpaid(ctx)
	if err != nil {
		return fmt.Errorf("reminder: %w", err)
	}
	slices.SortFunc(invoices, func(a, b Invoice) int {
		return cmp.Or(a.Due.Compare(b.Due), cmp.Compare(a.ID, b.ID))
	})
	var errs []error
	for _, inv := range invoices {
		if ctx.Err() != nil {
			errs = append(errs, ctx.Err())
			break
		}
		now := time.Now()
		if !now.After(inv.Due) || inv.Reminders >= maxReminders || now.Sub(inv.LastReminder) < pause {
			continue
		}
		subject := "Invoice " + inv.ID + " is overdue"
		body := fmt.Sprintf("Please pay %d.%02d EUR for invoice %s.", inv.Cents/100, inv.Cents%100, inv.ID)
		if err := mailer.Send(ctx, inv.Email, subject, body); err != nil {
			errs = append(errs, fmt.Errorf("invoice %s: %w", inv.ID, err))
			continue
		}
		if err := store.Reminded(ctx, inv.ID, now); err != nil {
			errs = append(errs, fmt.Errorf("invoice %s was sent, but not noted: %w", inv.ID, err))
		}
	}
	return errors.Join(errs...)
}
