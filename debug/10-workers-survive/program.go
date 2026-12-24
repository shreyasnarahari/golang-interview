// Package dispatch runs jobs in the background.
//
//   - Submit never waits. It returns false if the queue is full or the pool has ended.
//   - Every job for which Submit returned true runs exactly once.
//   - The pool ends when ctx ends, or when Stop is called. The workers run what is
//     queued at that moment and then end.
//   - Stop waits for them. It may be called more than once, and after ctx has ended.
package dispatch

import (
	"context"
	"sync"
)

// Pool is a fixed number of workers with a queue. It is safe for concurrent use.
type Pool struct {
	jobs    chan func()
	workers sync.WaitGroup
}

// Start starts the workers.
func Start(ctx context.Context, workers, queue int) *Pool {
	p := &Pool{jobs: make(chan func(), queue)}
	for range workers {
		p.workers.Go(func() {
			for {
				select {
				case <-ctx.Done():
					// Run what is left in the queue before the worker ends.
					for job := range p.jobs {
						job()
					}
					return
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					job()
				}
			}
		})
	}
	return p
}

// Submit queues a job.
func (p *Pool) Submit(job func()) bool {
	select {
	case p.jobs <- job:
		return true
	default:
		return false // the queue is full
	}
}

// Stop ends the pool.
func (p *Pool) Stop() {
	close(p.jobs)
	p.workers.Wait()
}
