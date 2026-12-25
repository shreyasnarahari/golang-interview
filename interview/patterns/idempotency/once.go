// Package once makes sure that an operation with side effects happens once per key.
package once

import (
	"context"
	"errors"
	"time"
)

// ErrMismatch says that a key was used before for another request.
var ErrMismatch = errors.New("once: key was used for a different request")

// Response is the stored result.
type Response struct {
	Status int
	Body   string
}

// Store remembers what has happened, by key. All methods may be called at the same time.
type Store struct{}

// New returns a Store that forgets a result keep after the operation has ended.
func New(keep time.Duration) *Store {
	panic("TODO: implement New")
}

// Do returns the result of op for this key.
//
//   - The first call runs op, and stores its result if the error is nil.
//   - A later call gets the stored result, with replayed = true, and does not run op.
//   - A call that comes while op runs waits for its end, or for the end of its own ctx.
//   - If op returns an error or panics, nothing is stored. The first caller gets the error or
//     the panic, and one of those who wait runs its own op.
//   - If fingerprint, a summary of the request, is not the one of the first call, Do returns
//     ErrMismatch at once.
//
// When the first caller goes away, op does not stop: it gets a context that does not end with
// ctx, but has its values. The first caller still waits for op.
func (s *Store) Do(ctx context.Context, key, fingerprint string, op func(context.Context) (Response, error)) (r Response, replayed bool, err error) {
	panic("TODO: implement Do")
}

// Len returns the number of keys in memory.
func (s *Store) Len() int {
	panic("TODO: implement Len")
}
