package drill

import "strings"

// FieldErrors maps the names of fields to what is wrong with them.
type FieldErrors map[string]string

func (e *FieldErrors) Error() string {
	var parts []string
	for _, field := range []string{"name", "email"} {
		if msg, ok := (*e)[field]; ok {
			parts = append(parts, field+": "+msg)
		}
	}
	return strings.Join(parts, "; ")
}

// Validate returns nil if the user is valid, and a *FieldErrors otherwise.
//
// The original returned the variable errs, a *FieldErrors, also when it was nil. The
// result of the function is an interface, which then holds the type *FieldErrors and the
// value nil. Such an interface is not equal to nil. An error is returned only where there
// is one.
func Validate(name, email string) error {
	errs := FieldErrors{}
	if name == "" {
		errs["name"] = "is empty"
	}
	if !strings.Contains(email, "@") {
		errs["email"] = "has no @"
	}
	if len(errs) == 0 {
		return nil
	}
	return &errs
}
