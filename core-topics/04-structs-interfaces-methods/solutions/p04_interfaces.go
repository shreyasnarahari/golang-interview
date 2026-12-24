package exercises

import "reflect"

type Speaker interface {
	Speak() string
}

type Dog struct {
	Name string
}

// Speak returns "Woof! I am " followed by the dog's name.
func (d *Dog) Speak() string {
	return "Woof! I am " + d.Name
}

// IsInterfaceDataNil reports whether there is no value behind s: either s is a
// nil interface, or it holds a nil pointer. In the second case s == nil is false,
// because the interface still holds a type.
func IsInterfaceDataNil(s Speaker) bool {
	if s == nil {
		return true
	}
	v := reflect.ValueOf(s)
	return v.Kind() == reflect.Pointer && v.IsNil()
}
