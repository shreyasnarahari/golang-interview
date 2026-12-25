// Package reconcile is the answer.
package reconcile

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Queue calls a function for each key that was added.
type Queue struct {
	reconcile func(context.Context, string) error
	workers   int
	backoff   time.Duration

	mu     sync.Mutex
	wake   *sync.Cond // the queue has grown, or it is over
	ready  []string   // keys to run, each at most once, and none that runs
	states map[string]*state
	over   bool
}

// state is what is known about a key. A key without one is idle and has never failed.
type state struct {
	waiting bool // is in ready
	running bool
	again   bool          // was added while it runs
	pause   time.Duration // before the next attempt, if the last one failed
	timer   *time.Timer   // for that attempt
}

// New returns a Queue.
func New(workers int, backoff time.Duration, reconcile func(ctx context.Context, key string) error) *Queue {
	q := &Queue{reconcile: reconcile, workers: workers, backoff: backoff, states: make(map[string]*state)}
	q.wake = sync.NewCond(&q.mu)
	return q
}

// Add says that something about key has changed.
func (q *Queue) Add(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.addLocked(key)
}

func (q *Queue) addLocked(key string) {
	s := q.states[key]
	if s == nil {
		s = new(state)
		q.states[key] = s
	}
	if s.timer != nil { // this run takes the place of the next attempt
		s.timer.Stop()
		s.timer = nil
	}
	switch {
	case s.running:
		s.again = true // it may have read the old state already
	case !s.waiting:
		s.waiting = true
		q.ready = append(q.ready, key)
		q.wake.Signal()
	}
}

// Run works until ctx ends, and returns when the last run has ended.
func (q *Queue) Run(ctx context.Context) {
	stop := context.AfterFunc(ctx, func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		q.over = true
		q.wake.Broadcast()
	})
	defer stop()
	var wg sync.WaitGroup
	for range q.workers {
		wg.Go(func() {
			for {
				key, ok := q.next()
				if !ok {
					return
				}
				q.finish(key, q.run(ctx, key))
			}
		})
	}
	wg.Wait()
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, s := range q.states {
		if s.timer != nil {
			s.timer.Stop()
		}
	}
}

func (q *Queue) next() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.ready) == 0 && !q.over {
		q.wake.Wait()
	}
	if q.over {
		return "", false
	}
	key := q.ready[0]
	q.ready = q.ready[1:]
	s := q.states[key]
	s.waiting, s.running = false, true
	return key, true
}

func (q *Queue) run(ctx context.Context, key string) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("reconcile: panic: %v", v)
		}
	}()
	return q.reconcile(ctx, key)
}

func (q *Queue) finish(key string, err error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	s := q.states[key]
	s.running = false
	if err != nil {
		s.pause = min(max(2*s.pause, q.backoff), 100*q.backoff)
	} else {
		s.pause = 0
	}
	switch {
	case s.again:
		s.again = false
		q.addLocked(key)
	case err != nil && !q.over:
		s.timer = time.AfterFunc(s.pause, func() { q.Add(key) })
	case err == nil:
		delete(q.states, key) // or every key that ever was stays in memory
	}
}
