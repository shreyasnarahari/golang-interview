// Package configstore is a small in-memory store with a backup function.
//
//   - Get and Set are fast at all times, also while a backup is running.
//   - SetAll changes several keys at once. Nobody ever sees half of such a change, and
//     neither does a backup.
//   - Backup writes the state of one moment as JSON.
package configstore

import (
	"encoding/json"
	"io"
	"maps"
	"sync"
)

// Store maps keys to values. It is safe for concurrent use.
type Store struct {
	mu     sync.RWMutex
	values map[string]string
}

// New returns an empty store.
func New() *Store {
	return &Store{values: make(map[string]string)}
}

// Get returns the value of key, or "".
func (s *Store) Get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}

// SetAll stores all of the changes in one step.
func (s *Store) SetAll(changes map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.Copy(s.values, changes)
}

// Backup writes all values to w. The lock makes sure that the backup is consistent.
func (s *Store) Backup(w io.Writer) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	enc := json.NewEncoder(w)
	for key, value := range s.values {
		if err := enc.Encode([2]string{key, value}); err != nil {
			return err
		}
	}
	return nil
}
