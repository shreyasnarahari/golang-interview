// Package configstore is the repaired version.
package configstore

import (
	"encoding/json"
	"io"
	"maps"
	"sync"
)

// Store maps keys to values. It is safe for concurrent use.
type Store struct {
	mu     sync.RWMutex // never held during input or output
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

// Backup writes all values to w. It copies them under the lock, which takes as long
// as the memory needs, and writes afterwards, which takes as long as w needs.
func (s *Store) Backup(w io.Writer) error {
	s.mu.RLock()
	values := maps.Clone(s.values)
	s.mu.RUnlock()
	enc := json.NewEncoder(w)
	for key, value := range values {
		if err := enc.Encode([2]string{key, value}); err != nil {
			return err
		}
	}
	return nil
}
