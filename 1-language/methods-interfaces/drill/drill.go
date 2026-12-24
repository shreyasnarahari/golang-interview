// Package drill: a wrong nil, method sets, embedding, and struct tags.
package drill

import (
	"io"
	"sync"
)

// Drill 2. Give each of the five types its String method, and Inc, Push and Set where a
// comment asks for them. Choose the receivers. The tests look at the method sets: a type
// whose values are meant to be copied has String on the value, and a type that must not
// be copied has none of its methods there.

// Celsius is a temperature. String returns "21.5°C".
type Celsius float64

// Money is an amount that never changes. String returns "12.05 EUR".
type Money struct {
	Cents    int64
	Currency string
}

// Counter counts from several goroutines. Inc adds 1, and String returns the number.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Stack holds words. Push adds one, and String returns them, joined by a space. The zero
// value is ready to use.
type Stack struct {
	words []string
}

// Header holds names and values, like http.Header. Set stores a value, and String returns
// the number of names, as in "3 fields". It is made with make(Header).
type Header map[string]string

// Drill 3. Base is given and must not change.

// Base is what all services have in common.
type Base struct {
	ID  string
	Log io.Writer
}

// Name returns the name of the service.
func (b *Base) Name() string { return "service " + b.ID }

// Close says goodbye.
func (b *Base) Close() error {
	_, err := io.WriteString(b.Log, "closed "+b.ID+"\n")
	return err
}

// Mailer is a service that owns a connection.
//
//   - It has the methods of Base without writing them again: Name is promoted.
//   - Its own Close closes the connection first, and then does what Base does. It returns
//     both errors, joined.
//   - Send counts mails and is safe for concurrent use. Its lock is nobody else's
//     business: a Mailer has no methods other than Name, Close, Send and Sent.
type Mailer struct{}

// NewMailer returns a mailer.
func NewMailer(id string, log io.Writer, conn io.Closer) *Mailer {
	panic("TODO: implement NewMailer")
}

// Send sends a mail.
func (m *Mailer) Send() {
	panic("TODO: implement Send")
}

// Sent returns how many mails were sent.
func (m *Mailer) Sent() int {
	panic("TODO: implement Sent")
}

// SetDefaults fills in the fields of a struct from their tags.
//
// Drill 4. ptr is a pointer to a struct. A field with a tag like `default:"8080"` that has
// its zero value gets the value from the tag. The types are string, bool, all kinds of int
// and time.Duration ("1m30s"), and types that are based on them. Fields that are structs
// are treated in the same way, with or without a tag. Fields that are not exported are
// ignored.
//
// Anything else is an error that names the field: a tag on a field of another type, or a
// value that does not fit. A ptr that is not a non-nil pointer to a struct is an error
// too. SetDefaults does not panic.
func SetDefaults(ptr any) error {
	panic("TODO: implement SetDefaults")
}
