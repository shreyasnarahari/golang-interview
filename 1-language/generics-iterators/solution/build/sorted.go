// Package sorted is the reference solution. The entries are in a sorted slice. A lookup
// takes a logarithmic number of comparisons. Set and Delete move the entries behind, which
// is fast up to some ten thousand of them. For more, a tree would be the better choice, with
// the same API.
package sorted

import (
	"iter"
	"slices"
)

// Map maps keys to values.
type Map[K, V any] struct {
	compare func(a, b K) int
	entries []entry[K, V] // in ascending order, without two keys that are the same
}

type entry[K, V any] struct {
	key   K
	value V
}

// New returns an empty map.
func New[K, V any](compare func(a, b K) int) *Map[K, V] {
	return &Map[K, V]{compare: compare}
}

// find returns the index of the first entry whose key is not before key, and whether it is
// this key.
func (m *Map[K, V]) find(key K) (int, bool) {
	return slices.BinarySearchFunc(m.entries, key, func(e entry[K, V], key K) int {
		return m.compare(e.key, key)
	})
}

// Set stores a value.
func (m *Map[K, V]) Set(key K, value V) {
	i, ok := m.find(key)
	if ok {
		m.entries[i].value = value
		return
	}
	m.entries = slices.Insert(m.entries, i, entry[K, V]{key, value})
}

// Get returns the value of a key.
func (m *Map[K, V]) Get(key K) (V, bool) {
	if i, ok := m.find(key); ok {
		return m.entries[i].value, true
	}
	var zero V
	return zero, false
}

// Delete removes a key. slices.Delete sets the free slot at the end to zero.
func (m *Map[K, V]) Delete(key K) {
	if i, ok := m.find(key); ok {
		m.entries = slices.Delete(m.entries, i, i+1)
	}
}

// Len returns the number of entries.
func (m *Map[K, V]) Len() int { return len(m.entries) }

// All yields all entries.
func (m *Map[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, e := range m.entries {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}

// Backward yields all entries, the last one first.
func (m *Map[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, e := range slices.Backward(m.entries) {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}

// Range yields the entries from lo up to, and not including, hi. The search happens when the
// loop begins, so that the iterator sees the map as it is then.
func (m *Map[K, V]) Range(lo, hi K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		first, _ := m.find(lo)
		for _, e := range m.entries[first:] {
			if m.compare(e.key, hi) >= 0 || !yield(e.key, e.value) {
				return
			}
		}
	}
}

// MapValues returns a new map with the results of f. An interface cannot have such a method:
// its method table would need an entry for each possible W.
func (m *Map[K, V]) MapValues[W any](f func(K, V) W) *Map[K, W] {
	out := &Map[K, W]{compare: m.compare, entries: make([]entry[K, W], 0, len(m.entries))}
	for k, v := range m.All() {
		out.entries = append(out.entries, entry[K, W]{k, f(k, v)})
	}
	return out
}

// Merge combines two sequences that are in the order of compare. It has to look at both
// before it knows which one is next, so both are pulled.
func Merge[K, V any](compare func(a, b K) int, a, b iter.Seq2[K, V]) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		nextA, stopA := iter.Pull2(a)
		defer stopA()
		nextB, stopB := iter.Pull2(b)
		defer stopB()
		ka, va, okA := nextA()
		kb, vb, okB := nextB()
		for okA || okB {
			if okA && (!okB || compare(ka, kb) <= 0) {
				if !yield(ka, va) {
					return
				}
				ka, va, okA = nextA()
			} else {
				if !yield(kb, vb) {
					return
				}
				kb, vb, okB = nextB()
			}
		}
	}
}
