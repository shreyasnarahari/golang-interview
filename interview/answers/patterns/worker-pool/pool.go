// Package pool is the answer.
package pool

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed is returned by Submit after Close was called.
var ErrClosed = errors.New("pool: closed")

// Pool runs jobs.
type Pool struct {
	jobs    chan func()
	closing chan struct{} // closed first: wakes those who wait in Submit
	once    sync.Once
	onPanic func(any)

	mu      sync.RWMutex // held for reading during Submit, for writing to close jobs
	workers sync.WaitGroup
}

// New starts a Pool.
func New(workers, queue int, onPanic func(any)) *Pool {
	p := &Pool{jobs: make(chan func(), queue), closing: make(chan struct{}), onPanic: onPanic}
	for range workers {
		p.workers.Go(func() {
			for job := range p.jobs {
				p.run(job)
			}
		})
	}
	return p
}

func (p *Pool) run(job func()) {
	defer func() {
		if v := recover(); v != nil && p.onPanic != nil {
			p.onPanic(v)
		}
	}()
	job()
}

// Submit hands over a job.
func (p *Pool) Submit(ctx context.Context, job func()) error {
	p.mu.RLock() // jobs is not closed as long as we hold it
	defer p.mu.RUnlock()
	select {
	case <-p.closing: // the select below would choose at random
		return ErrClosed
	default:
	}
	select {
	case p.jobs <- job:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-p.closing:
		return ErrClosed
	}
}

// Close stops accepting jobs, and waits until all accepted ones have ended.
func (p *Pool) Close() {
	p.once.Do(func() {
		close(p.closing)
		p.mu.Lock() // everybody has left Submit, and nobody gets in any more
		close(p.jobs)
		p.mu.Unlock()
	})
	p.workers.Wait()
}
