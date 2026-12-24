package exercises

type Speaker interface {
	Speak() string
}

type Dog struct {
	Name string
}

// Speak returns "Woof! I am " followed by the dog's name.
func (d *Dog) Speak() string {
	panic("TODO: implement Speak")
}

// IsInterfaceDataNil reports whether there is no value behind s: either s is a
// nil interface, or it holds a nil pointer. In the second case s == nil is false,
// because the interface still holds a type.
func IsInterfaceDataNil(s Speaker) bool {
	panic("TODO: implement IsInterfaceDataNil")
}
