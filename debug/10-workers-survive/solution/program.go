// Package dispatch is the repaired version.
package dispatch

import (
	"context"
	"sync"
)

// Pool is a fixed number of workers with a queue. It is safe for concurrent use.
type Pool struct {
	workers sync.WaitGroup

	// mu orders each send before the close, or after it.
	mu    sync.Mutex
	ended bool
	jobs  chan func()
}

// Start starts the workers.
func Start(ctx context.Context, workers, queue int) *Pool {
	p := &Pool{jobs: make(chan func(), queue)}
	for range workers {
		p.workers.Go(func() {
			for job := range p.jobs { // until it is closed and empty
				job()
			}
		})
	}
	stop := context.AfterFunc(ctx, p.end)
	go func() { // if Stop comes first, let go of the context
		p.workers.Wait()
		stop()
	}()
	return p
}

// Submit queues a job.
func (p *Pool) Submit(job func()) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ended {
		return false
	}
	select { // never waits, so the lock is held only for a moment
	case p.jobs <- job:
		return true
	default:
		return false // the queue is full
	}
}

// end closes the queue. It is the only place that does, for both ways to end.
func (p *Pool) end() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.ended {
		p.ended = true
		close(p.jobs)
	}
}

// Stop ends the pool.
func (p *Pool) Stop() {
	p.end()
	p.workers.Wait()
}
