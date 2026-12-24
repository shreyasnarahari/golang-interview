package exercises

import (
	"errors"
	"fmt"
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
	return fmt.Sprintf("validation failed on field '%s': %s", e.Field, e.Msg)
}

// PerformQuery simulates a database query. It returns nil for a positive id.
//
// For id 0 it returns an error that wraps ErrNotFound. For a negative id it
// returns an error that wraps a *ValidationError with Field "id" and Msg "must
// be non-negative". Both add context, so neither is returned as it is.
func PerformQuery(id int) error {
	if id < 0 {
		return fmt.Errorf("query error: %w", &ValidationError{Field: "id", Msg: "must be non-negative"})
	}
	if id == 0 {
		return fmt.Errorf("db failure: %w", ErrNotFound)
	}
	return nil
}
