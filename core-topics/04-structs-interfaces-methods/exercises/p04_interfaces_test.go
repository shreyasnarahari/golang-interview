package exercises

import "testing"

func TestPointerReceiverInterface(t *testing.T) {
	// Compile-time check: *Dog implements Speaker, and Dog does not.
	var _ Speaker = (*Dog)(nil)

	for _, name := range []string{"Rex", "Fido"} {
		var s Speaker = &Dog{Name: name}
		if got, want := s.Speak(), "Woof! I am "+name; got != want {
			t.Errorf("Speak() = %q; want %q", got, want)
		}
	}
}

// parrot implements Speaker with a value receiver, so an interface can hold
// one without any pointer.
type parrot struct{}

func (parrot) Speak() string { return "Hello" }

func TestNilInterfaceTrap(t *testing.T) {
	var d *Dog = nil  //nolint:staticcheck // SA4023 reports both ends of the comparison below
	var s Speaker = d // assign a nil *Dog to a Speaker

	// The interface is NOT nil, because it holds the type *Dog.
	if s == nil { //nolint:staticcheck // SA4023: it can never be true, and that is the lesson
		t.Fatal("an interface that holds a nil *Dog must not equal nil")
	}

	for _, tt := range []struct {
		name string
		s    Speaker
		want bool
	}{
		{"nil *Dog", s, true},
		{"nil interface", nil, true},
		{"empty Dog", &Dog{}, false},
		{"not a pointer", parrot{}, false},
	} {
		if got := IsInterfaceDataNil(tt.s); got != tt.want {
			t.Errorf("%s: IsInterfaceDataNil = %v; want %v", tt.name, got, tt.want)
		}
	}
}
