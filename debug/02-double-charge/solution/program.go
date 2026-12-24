// Package payments is the repaired version.
package payments

import (
	"errors"
	"sync"
)

// Receipt is the answer of the payment provider.
type Receipt struct {
	ID     string
	Amount int
}

// Service makes sure that a repeated request is not charged again.
type Service struct {
	charge func(amount int) (Receipt, error)

	mu       sync.Mutex
	payments map[string]*payment // finished successfully, or in progress
}

// payment is one attempt. receipt and err may be read after done is closed.
type payment struct {
	done    chan struct{}
	receipt Receipt
	err     error
}

var errAborted = errors.New("payments: the charge did not return")

// New returns a service that uses charge to talk to the provider.
func New(charge func(amount int) (Receipt, error)) *Service {
	return &Service{charge: charge, payments: make(map[string]*payment)}
}

// Pay charges amount, unless the key has been charged before.
func (s *Service) Pay(key string, amount int) (Receipt, error) {
	s.mu.Lock()
	if p, ok := s.payments[key]; ok {
		s.mu.Unlock()
		<-p.done
		return p.receipt, p.err
	}
	// The key is taken in the same critical section in which it was found free.
	p := &payment{done: make(chan struct{}), err: errAborted}
	s.payments[key] = p
	s.mu.Unlock()

	defer func() { // also if charge panics
		if p.err != nil {
			s.mu.Lock()
			delete(s.payments, key)
			s.mu.Unlock()
		}
		close(p.done)
	}()
	p.receipt, p.err = s.charge(amount)
	return p.receipt, p.err
}
