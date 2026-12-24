// Package drill: a deadlock to repair, and two small types to write.
package drill

// Lazy is a value that is loaded when it is first needed.
//
// Any number of goroutines may call Get. At most one load runs at a time, and
// the others wait for it. After a success, load is never called again, and every
// call returns the same value. An error is returned to the callers that waited for
// that load, and the next call of Get tries again. The same goes for a panic: it
// must not make the value unusable.
type Lazy[T any] struct{}

// NewLazy returns a Lazy that loads its value with load.
func NewLazy[T any](load func() (T, error)) *Lazy[T] {
	panic("TODO: implement NewLazy")
}

// Get returns the value and loads it if necessary.
func (l *Lazy[T]) Get() (T, error) {
	panic("TODO: implement Get")
}

// Limits is a configuration that is read all the time and changed rarely.
//
// Snapshot never waits for an Update. The map that it returns never changes
// afterwards, and the caller must not change it. Update calls f with a copy of the
// current limits, which f may change, and then publishes it. Concurrent updates are
// all kept. f may be called more than once.
type Limits struct{}

// Snapshot returns the current limits. The zero value has none.
func (l *Limits) Snapshot() map[string]int {
	panic("TODO: implement Snapshot")
}

// Update changes the limits.
func (l *Limits) Update(f func(limits map[string]int)) {
	panic("TODO: implement Update")
}
