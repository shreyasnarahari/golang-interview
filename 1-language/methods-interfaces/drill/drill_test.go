package drill

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	if err := Validate("ann", "ann@example.com"); err != nil {
		t.Errorf("a valid user: error of type %T, which is not nil", err)
	}
	err := Validate("", "ann")
	if fe, ok := errors.AsType[*FieldErrors](err); !ok || len(*fe) != 2 {
		t.Fatalf("an invalid user: %v (%T); want a *FieldErrors with two fields", err, err)
	}
	if want := "name: is empty; email: has no @"; err.Error() != want {
		t.Errorf("message %q; want %q", err, want)
	}
}

// methods returns the names of the methods of a type.
func methods(t reflect.Type) []string {
	var names []string
	for m := range t.Methods() {
		names = append(names, m.Name)
	}
	return names
}

func TestReceivers(t *testing.T) {
	for _, tt := range []struct {
		value          reflect.Type
		onValue, onPtr []string
	}{
		{reflect.TypeFor[Celsius](), []string{"String"}, []string{"String"}},
		{reflect.TypeFor[Money](), []string{"String"}, []string{"String"}},
		{reflect.TypeFor[Counter](), nil, []string{"Inc", "String"}},
		{reflect.TypeFor[Stack](), nil, []string{"Push", "String"}},
		{reflect.TypeFor[Header](), []string{"Set", "String"}, []string{"Set", "String"}},
	} {
		if got := methods(tt.value); !slices.Equal(got, tt.onValue) {
			t.Errorf("a value of type %s has the methods %v; want %v", tt.value.Name(), got, tt.onValue)
		}
		if got := methods(reflect.PointerTo(tt.value)); !slices.Equal(got, tt.onPtr) {
			t.Errorf("a *%s has the methods %v; want %v", tt.value.Name(), got, tt.onPtr)
		}
	}
}

// call uses reflection, so that this file compiles before you have written the methods.
func call(t *testing.T, v any, method string, args ...any) string {
	t.Helper()
	m := reflect.ValueOf(v).MethodByName(method)
	if !m.IsValid() {
		t.Fatalf("%T has no method %s", v, method)
	}
	var in []reflect.Value
	for _, a := range args {
		in = append(in, reflect.ValueOf(a))
	}
	if out := m.Call(in); len(out) == 1 {
		return fmt.Sprint(out[0])
	}
	return ""
}

func TestStrings(t *testing.T) {
	c, s, h := new(Counter), new(Stack), make(Header)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { call(t, c, "Inc") })
	}
	wg.Wait()
	call(t, s, "Push", "a")
	call(t, s, "Push", "b")
	call(t, h, "Set", "x", "1")
	call(t, h, "Set", "y", "2")
	call(t, h, "Set", "x", "3")
	for want, v := range map[string]any{
		"21.5°C": Celsius(21.5), "-3°C": Celsius(-3), "12.05 EUR": Money{1205, "EUR"}, "-0.07 USD": Money{-7, "USD"},
		"50": c, "a b": s, "2 fields": h,
	} {
		if got := call(t, v, "String"); got != want {
			t.Errorf("String of a %T = %q; want %q", v, got, want)
		}
	}
}

type closer struct {
	log *strings.Builder
	err error
}

func (c closer) Close() error {
	c.log.WriteString("connection closed\n")
	return c.err
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestMailer(t *testing.T) {
	var log strings.Builder
	broken := errors.New("broken")
	m := NewMailer("mail", &log, closer{&log, broken})
	if got, want := methods(reflect.TypeOf(m)), []string{"Close", "Name", "Send", "Sent"}; !slices.Equal(got, want) {
		t.Errorf("a *Mailer has the methods %v; want %v", got, want)
	}
	if got := call(t, m, "Name"); got != "service mail" {
		t.Errorf("Name = %q; want the one of Base", got)
	}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(m.Send)
	}
	wg.Wait()
	if n := m.Sent(); n != 50 {
		t.Errorf("Sent = %d; want 50", n)
	}
	closeMailer := func(m *Mailer) error {
		c, ok := any(m).(interface{ Close() error })
		if !ok {
			t.Fatal("a *Mailer has no Close")
		}
		return c.Close()
	}
	if err := closeMailer(m); !errors.Is(err, broken) {
		t.Errorf("Close = %v; want the error of the connection", err)
	}
	if want := "connection closed\nclosed mail\n"; log.String() != want {
		t.Errorf("Close did %q; want %q", log.String(), want)
	}
	full := errors.New("disk full")
	if err := closeMailer(NewMailer("x", failingWriter{full}, closer{&log, broken})); !errors.Is(err, broken) || !errors.Is(err, full) {
		t.Errorf("Close = %v; want both errors", err)
	}
}

type level int8

type config struct {
	Host    string        `default:"localhost" json:"host"`
	Port    int           `default:"8080"`
	Debug   bool          `default:"true"`
	Timeout time.Duration `default:"1m30s"`
	Level   level         `default:"-3"`
	Plain   string
	private string `default:"x"`
	TLS     struct {
		Version uint8
		Name    string `default:"a.b"`
	}
}

func TestSetDefaults(t *testing.T) {
	var c config
	if err := SetDefaults(&c); err != nil {
		t.Fatal(err)
	}
	want := config{Host: "localhost", Port: 8080, Debug: true, Timeout: 90 * time.Second, Level: -3}
	want.TLS.Name = "a.b"
	if c != want {
		t.Errorf("SetDefaults made %+v; want %+v", c, want)
	}
	c = config{Host: "example.com", Port: 1}
	if err := SetDefaults(&c); err != nil || c.Host != "example.com" || c.Port != 1 || c.Level != -3 || c.private != "" {
		t.Errorf("SetDefaults made %+v, %v; want the values that were set to stay", c, err)
	}
}

func TestSetDefaultsReportsErrors(t *testing.T) {
	var nothing *config
	for name, ptr := range map[string]any{
		"":    config{},
		" ":   nothing,
		"  ":  nil,
		"   ": new(int),
		"Port": &struct {
			Port int `default:"many"`
		}{},
		"Tiny": &struct {
			Tiny int8 `default:"300"`
		}{},
		"Fast": &struct {
			Fast bool `default:"yes"`
		}{},
		"List": &struct {
			List []string `default:"a"`
		}{},
		"Deep": &struct {
			Outer struct {
				Deep int `default:"x"`
			}
		}{},
		"Wait": &struct {
			Wait time.Duration `default:"10"`
		}{},
	} {
		if err := SetDefaults(ptr); err == nil || !strings.Contains(err.Error(), strings.TrimSpace(name)) {
			t.Errorf("SetDefaults(%T) = %v; want an error that names %q", ptr, err, name)
		}
	}
}
