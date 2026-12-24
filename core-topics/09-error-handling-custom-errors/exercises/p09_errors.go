package exercises

import (
	"errors"
)

// ErrNotFound means that no record has the given id.
var ErrNotFound = errors.New("record not found")

// ValidationError says which field was invalid, and why.
type ValidationError struct {
	Field string
	Msg   string
}

// Error returns the text: validation failed on field '<Field>': <Msg>
func (e *ValidationError) Error() string {
	panic("TODO: implement Error")
}

// PerformQuery simulates a database query. It returns nil for a positive id.
//
// For id 0 it returns an error that wraps ErrNotFound. For a negative id it
// returns an error that wraps a *ValidationError with Field "id" and Msg "must
// be non-negative". Both add context, so neither is returned as it is.
func PerformQuery(id int) error {
	panic("TODO: implement PerformQuery")
}
