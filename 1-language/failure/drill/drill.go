// Package drill: four small functions about errors, cleaning up, and panics.
package drill

import (
	"errors"
	"io"
	"time"
)

// errNoRows and errConnection belong to the storage. They are an implementation detail,
// which users of this package must not depend on.
var (
	errNoRows     = errors.New("storage: no rows")
	errConnection = errors.New("storage: connection refused")
)

// ErrNotFound is part of the API of this package.
var ErrNotFound = errors.New("user not found")

// FindUser looks up a user in the storage, which is given as a function.
//
//   - If the storage has no such user, the error matches ErrNotFound.
//   - Every error contains the text "find user", the ID and the original message, so that
//     an operator can see what happened.
//   - No error matches one of the storage's own errors with errors.Is. Otherwise, callers
//     would begin to rely on them, and the storage could never be replaced.
//   - An error that comes from the caller's side, context.Canceled or
//     context.DeadlineExceeded, still matches.
func FindUser(id int, load func(id int) (string, error)) (string, error) {
	panic("TODO: implement FindUser")
}

// RateLimitError says when another attempt makes sense.
type RateLimitError struct{ RetryAfter time.Duration }

func (e *RateLimitError) Error() string { return "rate limit reached" }

// RetryAfter returns the pause from the first *RateLimitError in err, however deep it is
// wrapped or joined with others.
func RetryAfter(err error) (time.Duration, bool) {
	panic("TODO: implement RetryAfter")
}

// WriteAll creates a file, writes data to it and closes it. The file is closed in every
// case if it was created. An error of Close is as bad as one of Write, because the data
// may be lost. The returned error matches everything that went wrong.
func WriteAll(create func() (io.WriteCloser, error), data []byte) error {
	panic("TODO: implement WriteAll")
}

// Guard calls f and then cleanup, whatever f does.
//
//   - If f or cleanup return errors, the returned error matches all of them.
//   - If f panics, cleanup still runs, and then the panic goes on with the same value and
//     with the original stack in the crash report.
//   - If f ends the goroutine with runtime.Goexit, cleanup still runs.
func Guard(f, cleanup func() error) error {
	panic("TODO: implement Guard")
}
