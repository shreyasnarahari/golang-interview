// Package controller processes requests from a queue and retries the ones that
// fail, in the style of a Kubernetes controller.
package controller

import (
	"context"
	"time"
)

// Request names an object that has to be reconciled.
type Request struct {
	Name    string
	Retries int
}

// Controller works on a queue of requests.
type Controller struct {
	queue      chan Request
	maxRetries int
	backoff    time.Duration
	reconcile  func(context.Context, Request) error
}

// New returns a controller whose queue holds up to size requests.
func New(size, maxRetries int, backoff time.Duration, reconcile func(context.Context, Request) error) *Controller {
	return &Controller{
		queue:      make(chan Request, size),
		maxRetries: maxRetries,
		backoff:    backoff,
		reconcile:  reconcile,
	}
}

// Enqueue adds a request. It waits while the queue is full.
func (c *Controller) Enqueue(ctx context.Context, req Request) {
	c.queue <- req
}

// Start starts the workers. They run until ctx ends.
func (c *Controller) Start(ctx context.Context, workers int) {
	for range workers {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case req := <-c.queue:
					c.process(ctx, req)
				}
			}
		}()
	}
}

// process reconciles one request. After a failure it is queued again, a little
// later each time, until it has used up its retries.
func (c *Controller) process(ctx context.Context, req Request) {
	if err := c.reconcile(ctx, req); err == nil || req.Retries >= c.maxRetries {
		return
	}
	req.Retries++
	go func() {
		time.Sleep(time.Duration(req.Retries) * c.backoff)
		c.Enqueue(ctx, req)
	}()
}
