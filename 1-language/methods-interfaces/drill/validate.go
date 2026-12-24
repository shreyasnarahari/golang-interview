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
// Drill 1. This function is written already, and wrong. Its callers report that every
// user is invalid, with an empty message. Repair it. FieldErrors stays as it is.
func Validate(name, email string) error {
	var errs *FieldErrors
	add := func(field, msg string) {
		if errs == nil {
			errs = &FieldErrors{}
		}
		(*errs)[field] = msg
	}
	if name == "" {
		add("name", "is empty")
	}
	if !strings.Contains(email, "@") {
		add("email", "has no @")
	}
	return errs
}
