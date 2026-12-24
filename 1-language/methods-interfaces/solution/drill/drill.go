// Package drill holds the reference solutions.
package drill

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Celsius is a temperature: small, and a plain value.
type Celsius float64

func (c Celsius) String() string { return strconv.FormatFloat(float64(c), 'f', -1, 64) + "°C" }

// Money never changes, so everybody may have a copy.
type Money struct {
	Cents    int64
	Currency string
}

func (m Money) String() string {
	sign, cents := "", m.Cents
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, cents/100, cents%100, m.Currency)
}

// Counter has a mutex. A copy would have a lock and a number of its own.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Inc adds 1.
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strconv.Itoa(c.n)
}

// Stack changes its slice, and the caller has to see that. If one method needs a pointer,
// all of them get one.
type Stack struct {
	words []string
}

// Push adds a word.
func (s *Stack) Push(word string) { s.words = append(s.words, word) }

func (s *Stack) String() string { return strings.Join(s.words, " ") }

// Header is a map, which is a pointer already.
type Header map[string]string

// Set stores a value.
func (h Header) Set(name, value string) { h[name] = value }

func (h Header) String() string { return fmt.Sprintf("%d fields", len(h)) }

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

// Mailer embeds Base, because it wants its methods. The mutex is an ordinary field with a
// name. If it were embedded, Lock and Unlock would be methods of the Mailer.
type Mailer struct {
	Base
	conn io.Closer

	mu   sync.Mutex
	sent int
}

// NewMailer returns a mailer.
func NewMailer(id string, log io.Writer, conn io.Closer) *Mailer {
	return &Mailer{Base: Base{ID: id, Log: log}, conn: conn}
}

// Close hides the promoted method, and calls it by its full name.
func (m *Mailer) Close() error {
	return errors.Join(m.conn.Close(), m.Base.Close())
}

// Send sends a mail.
func (m *Mailer) Send() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent++
}

// Sent returns how many mails were sent.
func (m *Mailer) Sent() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sent
}

// SetDefaults fills in the fields of a struct from their tags.
func SetDefaults(ptr any) error {
	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("drill: %T is not a pointer to a struct, or is nil", ptr)
	}
	return setDefaults(v.Elem()) // Elem of a pointer can be set; the pointer's copy cannot
}

func setDefaults(v reflect.Value) error {
	for i := range v.NumField() {
		info, field := v.Type().Field(i), v.Field(i)
		if !info.IsExported() {
			continue // Set would panic
		}
		if field.Kind() == reflect.Struct {
			if err := setDefaults(field); err != nil {
				return fmt.Errorf("%s.%w", info.Name, err)
			}
			continue
		}
		text, ok := info.Tag.Lookup("default")
		if !ok || !field.IsZero() {
			continue
		}
		if err := setField(field, text); err != nil {
			return fmt.Errorf("%s: %w", info.Name, err)
		}
	}
	return nil
}

func setField(field reflect.Value, text string) error {
	switch field.Kind() { // the kind is the same for types that are based on a type
	case reflect.String:
		field.SetString(text)
	case reflect.Bool:
		b, err := strconv.ParseBool(text)
		if err != nil {
			return err
		}
		field.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == reflect.TypeFor[time.Duration]() {
			d, err := time.ParseDuration(text)
			if err != nil {
				return err
			}
			field.SetInt(int64(d))
			return nil
		}
		n, err := strconv.ParseInt(text, 10, field.Type().Bits()) // notices an overflow
		if err != nil {
			return err
		}
		field.SetInt(n)
	default:
		return fmt.Errorf("a default for the type %s is not supported", field.Type())
	}
	return nil
}
