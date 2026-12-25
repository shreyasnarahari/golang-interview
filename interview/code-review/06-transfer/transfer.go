// Package transfer moves money between accounts.
package transfer

import (
	"errors"
	"sync"
	"time"
)

type Account struct {
	mu      sync.Mutex
	ID      string
	balance float64
	history []Entry
}

type Entry struct {
	Time   time.Time
	Amount float64
}

func Open(id string, balance float64) *Account { return &Account{ID: id, balance: balance} }

func (a *Account) Balance() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// History returns all movements of the account.
func (a *Account) History() []Entry {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.history
}

var ErrNoMoney = errors.New("transfer: not enough money")

// Transfer moves amount from one account to another.
func Transfer(from, to *Account, amount float64) error {
	if from.Balance() < amount {
		return ErrNoMoney
	}
	from.mu.Lock()
	defer from.mu.Unlock()
	to.mu.Lock()
	defer to.mu.Unlock()
	from.balance -= amount
	to.balance += amount
	now := time.Now()
	from.history = append(from.history, Entry{now, -amount})
	to.history = append(to.history, Entry{now, amount})
	return nil
}
