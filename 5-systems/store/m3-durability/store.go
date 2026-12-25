// Package durable keeps a store on disk. It is milestone 3 of the store.
//
//  1. A write that has returned without an error is never lost, whether the process is
//     killed or the power fails. With Options.SyncEvery, a power loss may take the writes
//     of that last interval with it, but a killed process still loses nothing.
//  2. Without SyncEvery, a value that a read has returned is never lost either.
//  3. A write that was in progress at the end is either there or not. It does not keep
//     Open from working, and it damages nothing else.
//  4. Damage in any other place makes Open return ErrCorrupt. Nothing is ever skipped
//     silently. The one thing that may look like an unfinished write is the last record.
//  5. Open gives the same state, whether or not a Snapshot was in progress at the end, and
//     whether or not that Snapshot has failed.
//  6. After a Sync that failed, no write is accepted until the store is opened again.
//     Reading still works.
//  7. A write that returns an error is not visible. The next Open may show it, because
//     nobody knows how far it came.
//  8. After a Snapshot, the space on disk is proportional to the live data. Writes go on
//     while it runs.
//  9. A directory can be open only once.
//
// Deadlines are moments of the wall clock, and they go on while the store is closed.
package durable

import (
	"errors"
	"iter"
	"time"

	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
)

// ErrCorrupt says that the files are damaged. Errors from Open wrap it.
var ErrCorrupt = errors.New("durable: the data is damaged")

// Options are the options of Open. The zero value is the safe choice.
type Options struct {
	// FS is the file system. nil means the real one.
	FS vfs.FS
	// SyncEvery is how long a write that has returned may stay without protection from a
	// power loss. 0 means not at all: every write is durable when it returns.
	SyncEvery time.Duration
}

// Store is a core.Store that survives its process. All methods may be called at the same
// time.
type Store struct{}

// Open opens the store in dir, or creates it. If another Store has the directory open, it
// returns vfs.ErrLocked.
func Open(dir string, opts Options) (*Store, error) {
	panic("TODO: implement Open")
}

// Get works like the method of core.Store.
func (s *Store) Get(key string) (core.Item, bool) {
	panic("TODO: implement Get")
}

// Range works like the method of core.Store.
func (s *Store) Range(from, to string) iter.Seq2[string, core.Item] {
	panic("TODO: implement Range")
}

// Len works like the method of core.Store.
func (s *Store) Len() int {
	panic("TODO: implement Len")
}

// Set works like the method of core.Store.
func (s *Store) Set(key string, it core.Item) error {
	panic("TODO: implement Set")
}

// Delete works like the method of core.Store.
func (s *Store) Delete(key string) (bool, error) {
	panic("TODO: implement Delete")
}

// CompareAndSwap works like the method of core.Store.
func (s *Store) CompareAndSwap(key, old, new string) (bool, error) {
	panic("TODO: implement CompareAndSwap")
}

// Snapshot writes the current state to disk and removes what it replaces. If it returns an
// error, nothing is lost, and it can be called again.
func (s *Store) Snapshot() error {
	panic("TODO: implement Snapshot")
}

// Close makes every write durable and closes the store. Afterwards, writes return an error.
func (s *Store) Close() error {
	panic("TODO: implement Close")
}
