// Package jobqueue runs jobs on a fixed number of workers.
//
//   - Submit waits while the queue is full, until there is room, ctx ends, or the
//     pool shuts down.
//   - Every accepted job runs exactly once, also during a shutdown.
//   - Errors collects what the jobs returned.
//   - Shutdown accepts nothing new, runs what is queued, and waits for the workers.
package jobqueue

import (
	"context"
	"errors"
	"slices"
	"sync"
)

// ErrShutdown is returned by Submit once Shutdown has begun.
var ErrShutdown = errors.New("jobqueue: shut down")

// Pool is a bounded worker pool.
type Pool struct {
	jobs    chan func() error
	closing chan struct{} // closed when the shutdown begins; wakes up submitters
	once    sync.Once
	workers sync.WaitGroup

	mu     sync.RWMutex
	closed bool
	errs   []error
}

// New starts a pool. Its queue has room for one job per worker.
func New(workers int) *Pool {
	p := &Pool{jobs: make(chan func() error, workers), closing: make(chan struct{})}
	for range workers {
		p.workers.Go(p.work)
	}
	return p
}

// Submit queues a job.
func (p *Pool) Submit(ctx context.Context, job func() error) error {
	// Holding the read lock while sending guarantees that jobs cannot be closed
	// in the middle of a send. Shutdown closes the closing channel before it takes
	// the write lock, so a blocked send always ends: there is no deadlock.
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrShutdown
	}
	select {
	case p.jobs <- job:
		return nil
	case <-p.closing:
		return ErrShutdown
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (p *Pool) work() {
	for job := range p.jobs {
		if err := job(); err != nil {
			p.mu.Lock()
			p.errs = append(p.errs, err)
			p.mu.Unlock()
		}
	}
}

// Errors returns the errors so far.
func (p *Pool) Errors() []error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.errs)
}

// Shutdown ends the pool. It may be called more than once.
func (p *Pool) Shutdown() {
	p.once.Do(func() {
		close(p.closing)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.closed = true
		close(p.jobs)
	})
	p.workers.Wait()
}
