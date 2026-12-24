// Package b lets clients wait for the next price of a product.
//
//   - Wait returns the first price of the product that is published after Wait has
//     been called, or the cause of ctx if that ends first.
//   - Publish never waits for a client.
//   - Nothing is left of a call of Wait when it has returned.
package b

import (
	"context"
	"sync"
)

// Service distributes prices.
type Service struct {
	mu sync.Mutex
	// waiting has the clients of each product. A client gets at most one price, so
	// its channel needs one slot, and a send never blocks.
	waiting map[string]map[chan int]struct{}
}

// New returns a service.
func New() *Service {
	return &Service{waiting: make(map[string]map[chan int]struct{})}
}

// Publish announces a new price.
func (s *Service) Publish(product string, price int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for client := range s.waiting[product] {
		client <- price
	}
	delete(s.waiting, product) // they have all got their price
}

// Wait returns the next price of a product. It needs no goroutine, and whoever puts
// something into the shared state takes it out again.
func (s *Service) Wait(ctx context.Context, product string) (int, error) {
	client := make(chan int, 1)
	s.mu.Lock()
	if s.waiting[product] == nil {
		s.waiting[product] = make(map[chan int]struct{})
	}
	s.waiting[product][client] = struct{}{}
	s.mu.Unlock()

	select {
	case p := <-client:
		return p, nil
	case <-ctx.Done():
		s.leave(product, client)
		return 0, context.Cause(ctx)
	}
}

func (s *Service) leave(product string, client chan int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.waiting[product], client)
	if len(s.waiting[product]) == 0 {
		delete(s.waiting, product)
	}
}
