// Package pool runs jobs with a fixed number of workers.
package pool

import (
	"context"
	"errors"
)

// ErrClosed is returned by Submit after Close was called.
var ErrClosed = errors.New("pool: closed")

// Pool runs jobs. All methods may be called at the same time, also from within a job.
type Pool struct{}

// New starts a Pool with the given number of workers. Up to queue jobs can wait. onPanic is
// called with the value if a job panics, and the worker goes on.
func New(workers, queue int, onPanic func(any)) *Pool {
	panic("TODO: implement New")
}

// Submit hands over a job. If the queue is full, it waits for room until ctx ends, and then
// returns the error of ctx. If it returns nil, the job will run.
//
// After Close was called, Submit returns ErrClosed, also if it was waiting at that moment.
func (p *Pool) Submit(ctx context.Context, job func()) error {
	panic("TODO: implement Submit")
}

// Close stops accepting jobs, and waits until all accepted ones have ended. It may be called
// more than once, and every call waits.
func (p *Pool) Close() {
	panic("TODO: implement Close")
}
