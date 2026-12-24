// Package sorted has a map whose keys are in order.
//
//  1. The order is the one of the comparison function that New gets, and nothing else. Keys
//     that compare as 0 are the same key.
//  2. All yields the entries in ascending order of the keys, and Backward in descending
//     order.
//  3. Range yields the entries with lo <= key < hi. It finds the first one without looking
//     at all those before it.
//  4. A loop may end early. The map must not be changed during a loop.
//  5. Merge combines two sequences that are in order into one. For keys that are in both,
//     the entry of a comes first. It asks for values only as they are needed, and when it
//     ends, for whatever reason, it has stopped both.
//  6. MapValues returns a new map with the same keys and order, and new values, whose type
//     can be a different one.
//  7. An entry that has been deleted is not kept alive.
package sorted

import "iter"

// Map maps keys to values. It is not safe for concurrent use.
type Map[K, V any] struct{}

// New returns an empty map. compare returns a negative number if a comes before b, 0 if they
// are the same, and a positive number otherwise.
func New[K, V any](compare func(a, b K) int) *Map[K, V] {
	panic("TODO: implement New")
}

// Set stores a value.
func (m *Map[K, V]) Set(key K, value V) {
	panic("TODO: implement Set")
}

// Get returns the value of a key, and whether there is one.
func (m *Map[K, V]) Get(key K) (V, bool) {
	panic("TODO: implement Get")
}

// Delete removes a key, if it is there.
func (m *Map[K, V]) Delete(key K) {
	panic("TODO: implement Delete")
}

// Len returns the number of entries.
func (m *Map[K, V]) Len() int {
	panic("TODO: implement Len")
}

// All yields all entries.
func (m *Map[K, V]) All() iter.Seq2[K, V] {
	panic("TODO: implement All")
}

// Backward yields all entries, the last one first.
func (m *Map[K, V]) Backward() iter.Seq2[K, V] {
	panic("TODO: implement Backward")
}

// Range yields the entries from lo up to, and not including, hi.
func (m *Map[K, V]) Range(lo, hi K) iter.Seq2[K, V] {
	panic("TODO: implement Range")
}

// MapValues returns a new map with the results of f. It has a type parameter of its own,
// which methods may have since Go 1.27. Why can this method not be part of an interface?
func (m *Map[K, V]) MapValues[W any](f func(K, V) W) *Map[K, W] {
	panic("TODO: implement MapValues")
}

// Merge combines two sequences that are in the order of compare.
func Merge[K, V any](compare func(a, b K) int, a, b iter.Seq2[K, V]) iter.Seq2[K, V] {
	panic("TODO: implement Merge")
}
