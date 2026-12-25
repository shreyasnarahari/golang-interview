// Package once is the answer.
package once

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrMismatch says that a key was used before for another request.
var ErrMismatch = errors.New("once: key was used for a different request")

// Response is the stored result.
type Response struct {
	Status int
	Body   string
}

// Store remembers what has happened, by key.
type Store struct {
	keep time.Duration
	mu   sync.Mutex
	keys map[string]*record
}

// record is an operation that runs or has ended well. If it fails, it is removed from the map
// before done is closed.
type record struct {
	fingerprint string
	done        chan struct{}
	ok          bool // valid after done is closed, like response
	response    Response
}

// New returns a Store that forgets a result keep after the operation has ended.
func New(keep time.Duration) *Store {
	return &Store{keep: keep, keys: make(map[string]*record)}
}

// Do returns the result of op for this key.
func (s *Store) Do(ctx context.Context, key, fingerprint string, op func(context.Context) (Response, error)) (r Response, replayed bool, err error) {
	for {
		s.mu.Lock()
		rec, found := s.keys[key]
		if !found { // looking and claiming are one step
			rec = &record{fingerprint: fingerprint, done: make(chan struct{})}
			s.keys[key] = rec
			s.mu.Unlock()
			r, err = s.run(ctx, key, rec, op)
			return r, false, err
		}
		s.mu.Unlock()
		if rec.fingerprint != fingerprint {
			return Response{}, false, ErrMismatch
		}
		select {
		case <-rec.done:
			if rec.ok {
				return rec.response, true, nil
			}
			// It has failed. Try to be the next one.
		case <-ctx.Done():
			return Response{}, false, ctx.Err()
		}
	}
}

func (s *Store) run(ctx context.Context, key string, rec *record, op func(context.Context) (Response, error)) (Response, error) {
	defer func() { // also after a panic
		s.mu.Lock()
		if !rec.ok {
			delete(s.keys, key)
		}
		s.mu.Unlock()
		close(rec.done)
		if rec.ok {
			time.AfterFunc(s.keep, func() {
				s.mu.Lock()
				defer s.mu.Unlock()
				delete(s.keys, key)
			})
		}
	}()
	r, err := op(context.WithoutCancel(ctx)) // money may be on its way already
	if err == nil {
		rec.response, rec.ok = r, true
	}
	return r, err
}

// Len returns the number of keys in memory.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.keys)
}
