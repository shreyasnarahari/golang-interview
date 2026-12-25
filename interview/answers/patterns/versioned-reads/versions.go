// Package versions is the answer.
package versions

import (
	"slices"
	"sync"
)

// Store keeps several versions of each value.
type Store struct {
	mu   sync.RWMutex
	now  uint64 // the number of the last Put
	keys map[string][]version
	open map[uint64]int // how many snapshots there are, by number
}

// version is a value, and the Put that wrote it. The versions of a key are in ascending order.
type version struct {
	at    uint64
	value *string // nil is a deletion
}

// New returns an empty Store.
func New() *Store {
	return &Store{keys: make(map[string][]version), open: make(map[uint64]int)}
}

// Put writes several keys in one step.
func (s *Store) Put(changes map[string]*string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now++
	seen := s.openLocked()
	for key, value := range changes {
		if value != nil {
			value = new(*value) // the caller may change theirs
		}
		s.keys[key] = append(s.keys[key], version{s.now, value})
		s.cleanLocked(key, seen)
	}
}

// openLocked returns the numbers of the open snapshots, in ascending order.
func (s *Store) openLocked() []uint64 {
	var seen []uint64
	for n := range s.open {
		seen = append(seen, n)
	}
	slices.Sort(seen)
	return seen
}

// cleanLocked removes the versions of a key that nobody can see.
func (s *Store) cleanLocked(key string, seen []uint64) {
	all := s.keys[key]
	var kept []version
	for i, v := range all {
		if i < len(all)-1 {
			// It is visible to snapshots from its own number up to the one before the next.
			j, _ := slices.BinarySearch(seen, v.at)
			if j == len(seen) || seen[j] >= all[i+1].at {
				continue
			}
		}
		if len(kept) == 0 && v.value == nil {
			continue // a deletion with nothing before it says the same as no version
		}
		kept = append(kept, v)
	}
	if len(kept) == 0 {
		delete(s.keys, key)
		return
	}
	s.keys[key] = kept // a new slice, so the old values are free
}

// Snapshot returns a view of the present state.
func (s *Store) Snapshot() *Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open[s.now]++
	return &Snapshot{store: s, at: s.now}
}

// Versions returns how many versions are in memory.
func (s *Store) Versions() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, all := range s.keys {
		n += len(all)
	}
	return n
}

// Snapshot is the state at one moment.
type Snapshot struct {
	store *Store
	at    uint64
	once  sync.Once
}

// Get returns the value that key had at that moment.
func (sn *Snapshot) Get(key string) (string, bool) {
	sn.store.mu.RLock()
	defer sn.store.mu.RUnlock()
	for _, v := range slices.Backward(sn.store.keys[key]) {
		if v.at <= sn.at {
			if v.value == nil {
				return "", false
			}
			return *v.value, true
		}
	}
	return "", false
}

// Close ends the use of the snapshot.
func (sn *Snapshot) Close() {
	sn.once.Do(func() {
		s := sn.store
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.open[sn.at]--; s.open[sn.at] > 0 {
			return
		}
		delete(s.open, sn.at)
		seen := s.openLocked()
		for key := range s.keys {
			s.cleanLocked(key, seen)
		}
	})
}
