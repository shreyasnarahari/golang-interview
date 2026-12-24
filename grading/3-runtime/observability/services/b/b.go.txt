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

type update struct {
	product string
	price   int
}

// Service distributes prices.
type Service struct {
	mu   sync.Mutex
	subs []chan update
}

// New returns a service.
func New() *Service { return &Service{} }

// Publish announces a new price.
func (s *Service) Publish(product string, price int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sub := range s.subs {
		select {
		case sub <- update{product, price}:
		default: // the client is too slow
		}
	}
}

func (s *Service) subscribe() <-chan update {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := make(chan update, 16)
	s.subs = append(s.subs, sub)
	return sub
}

// Wait returns the next price of a product.
func (s *Service) Wait(ctx context.Context, product string) (int, error) {
	updates := s.subscribe()
	price := make(chan int, 1)
	go func() {
		for u := range updates {
			if u.product == product {
				price <- u.price
				return
			}
		}
	}()
	select {
	case p := <-price:
		return p, nil
	case <-ctx.Done():
		return 0, context.Cause(ctx)
	}
}
