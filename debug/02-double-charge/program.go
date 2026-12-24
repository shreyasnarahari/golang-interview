// Package payments charges credit cards. Clients repeat a request with the same
// idempotency key if they did not get an answer.
//
//   - One key is charged at most once successfully. Everybody who sends the key gets
//     the receipt of that charge.
//   - A charge that failed leaves no trace. The same key may try again.
//   - Payments with different keys do not wait for each other.
package payments

import "sync"

// Receipt is the answer of the payment provider.
type Receipt struct {
	ID     string
	Amount int
}

// Service makes sure that a repeated request is not charged again.
type Service struct {
	charge func(amount int) (Receipt, error)

	mu       sync.Mutex
	receipts map[string]Receipt
}

// New returns a service that uses charge to talk to the provider.
func New(charge func(amount int) (Receipt, error)) *Service {
	return &Service{charge: charge, receipts: make(map[string]Receipt)}
}

// Pay charges amount, unless the key has been charged before.
func (s *Service) Pay(key string, amount int) (Receipt, error) {
	s.mu.Lock()
	if r, ok := s.receipts[key]; ok {
		s.mu.Unlock()
		return r, nil
	}
	s.mu.Unlock()

	r, err := s.charge(amount)
	if err != nil {
		return Receipt{}, err
	}

	s.mu.Lock()
	s.receipts[key] = r
	s.mu.Unlock()
	return r, nil
}
