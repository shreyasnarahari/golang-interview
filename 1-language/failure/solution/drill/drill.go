// Package drill holds the reference solutions.
package drill

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

var (
	errNoRows     = errors.New("storage: no rows")
	errConnection = errors.New("storage: connection refused")
)

// ErrNotFound is part of the API of this package.
var ErrNotFound = errors.New("user not found")

// FindUser looks up a user. It is the border between two layers, so it decides which
// errors are part of the contract (%w) and which are only a message (%v).
func FindUser(id int, load func(id int) (string, error)) (string, error) {
	name, err := load(id)
	switch {
	case err == nil:
		return name, nil
	case errors.Is(err, errNoRows):
		return "", fmt.Errorf("find user %d: %w (%v)", id, ErrNotFound, err)
	case errors.Is(err, context.Canceled):
		return "", fmt.Errorf("find user %d: %w (%v)", id, context.Canceled, err)
	case errors.Is(err, context.DeadlineExceeded):
		return "", fmt.Errorf("find user %d: %w (%v)", id, context.DeadlineExceeded, err)
	}
	return "", fmt.Errorf("find user %d: %v", id, err)
}

// RateLimitError says when another attempt makes sense.
type RateLimitError struct{ RetryAfter time.Duration }

func (e *RateLimitError) Error() string { return "rate limit reached" }

// RetryAfter returns the pause from the first *RateLimitError in err.
func RetryAfter(err error) (time.Duration, bool) {
	if e, ok := errors.AsType[*RateLimitError](err); ok {
		return e.RetryAfter, true
	}
	return 0, false
}

// WriteAll creates a file, writes data to it and closes it. The result has a name, so that
// the deferred function can still change it.
func WriteAll(create func() (io.WriteCloser, error), data []byte) (err error) {
	f, err := create()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.Write(data)
	return err
}

// Guard calls f and then cleanup. It does not recover: a deferred function runs during a
// panic anyway, and the panic then goes on by itself, with everything that belongs to it.
func Guard(f, cleanup func() error) (err error) {
	defer func() { err = errors.Join(err, cleanup()) }()
	return f()
}
