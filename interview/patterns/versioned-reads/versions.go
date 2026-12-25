// Package versions is a map that remembers.
package versions

// Store keeps several versions of each value. All methods may be called at the same time.
type Store struct{}

// New returns an empty Store.
func New() *Store {
	panic("TODO: implement New")
}

// Put writes several keys in one step: every snapshot sees all of them or none. A nil value
// deletes a key. The caller may change the map afterwards.
func (s *Store) Put(changes map[string]*string) {
	panic("TODO: implement Put")
}

// Snapshot returns a view of the present state, which never changes. It takes the same time,
// however many keys there are. Close must be called when it is no longer needed.
func (s *Store) Snapshot() *Snapshot {
	panic("TODO: implement Snapshot")
}

// Versions returns how many versions are in memory, of all keys together. A version is kept
// only if it is the newest one of its key and not a deletion, or if a snapshot that is open
// can see it. A deletion counts as long as it has to hide an older version of its key.
// Versions that nobody can see any more are gone after the next Put of the same key, or after
// the Close of the last snapshot that could see them.
func (s *Store) Versions() int {
	panic("TODO: implement Versions")
}

// Snapshot is the state at one moment.
type Snapshot struct{}

// Get returns the value that key had at that moment.
func (sn *Snapshot) Get(key string) (string, bool) {
	panic("TODO: implement Get")
}

// Close ends the use of the snapshot. It may be called more than once.
func (sn *Snapshot) Close() {
	panic("TODO: implement Close")
}
