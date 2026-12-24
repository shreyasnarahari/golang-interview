package exercises

import (
	"errors"
	"strings"
	"testing"
)

func TestValidationErrorText(t *testing.T) {
	for _, tt := range []struct {
		err  *ValidationError
		want string
	}{
		{&ValidationError{Field: "id", Msg: "must be non-negative"}, "validation failed on field 'id': must be non-negative"},
		{&ValidationError{Field: "email", Msg: "is empty"}, "validation failed on field 'email': is empty"},
	} {
		// Call Error directly. fmt would recover a panic and print it.
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q; want %q", got, tt.want)
		}
	}
}

func TestNotFoundIsWrapped(t *testing.T) {
	err := PerformQuery(0)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("PerformQuery(0) = %v; want an error that wraps ErrNotFound", err)
	}
	if err == ErrNotFound {
		t.Error("PerformQuery(0) returned ErrNotFound itself, without context")
	}
	if !strings.Contains(err.Error(), ErrNotFound.Error()) {
		t.Errorf("the text %q does not mention %q", err, ErrNotFound)
	}
}

func TestValidationErrorIsWrapped(t *testing.T) {
	err := PerformQuery(-1)
	valErr, ok := errors.AsType[*ValidationError](err)
	if !ok {
		t.Fatalf("PerformQuery(-1) = %v; want an error that wraps a *ValidationError", err)
	}
	if want := (ValidationError{Field: "id", Msg: "must be non-negative"}); *valErr != want {
		t.Errorf("PerformQuery(-1) wraps %+v; want %+v", *valErr, want)
	}
	if err == error(valErr) {
		t.Error("PerformQuery(-1) returned the *ValidationError itself, without context")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("an invalid id is not the same as a missing record")
	}
}

func TestValidID(t *testing.T) {
	for _, id := range []int{1, 42} {
		// A nil *ValidationError in an error interface would not equal nil.
		if err := PerformQuery(id); err != nil {
			t.Errorf("PerformQuery(%d) = %v; want nil", id, err)
		}
	}
}
