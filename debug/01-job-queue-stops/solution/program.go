// Package jobqueue is the repaired version.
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

	// mu keeps Shutdown from closing jobs during a send. Submitters hold it while
	// they wait for a worker, so a worker must never take it.
	mu     sync.RWMutex
	closed bool

	errMu sync.Mutex // held only for a moment, by anybody
	errs  []error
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
			p.errMu.Lock()
			p.errs = append(p.errs, err)
			p.errMu.Unlock()
		}
	}
}

// Errors returns the errors so far.
func (p *Pool) Errors() []error {
	p.errMu.Lock()
	defer p.errMu.Unlock()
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
