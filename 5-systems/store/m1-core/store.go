// Package core keeps keys and values in memory. It is milestone 1 of the store.
//
//  1. Every history of concurrent operations on a key is linearizable: each operation
//     happens at one moment between its call and its return.
//  2. An expired key is never visible, and expiry never removes a newer value.
//  3. The memory in use is proportional to the live data, and not to the number of
//     operations. What a key held is free within a second after its time has come, even
//     if nobody ever uses the store again.
//  4. Range shows the store as it was at one moment, and does not block writers for as
//     long as the loop runs.
//
// "Live" is what Get would return now.
package core

import (
	"iter"
	"time"
)

// Item is what the store holds for a key.
type Item struct {
	Value   string
	Expires time.Time // the first moment at which the key is gone; zero means never
}

// Store is an ordered map in memory. All methods may be called at the same time.
type Store struct{}

// New returns an empty Store.
func New() *Store {
	panic("TODO: implement New")
}

// Get returns the item of key, and whether there is one.
func (s *Store) Get(key string) (Item, bool) {
	panic("TODO: implement Get")
}

// Set stores it under key. It replaces the value and the time at which the key expires.
// If that time has come already, the key is gone afterwards.
func (s *Store) Set(key string, it Item) {
	panic("TODO: implement Set")
}

// Delete removes key and reports whether it was there.
func (s *Store) Delete(key string) bool {
	panic("TODO: implement Delete")
}

// CompareAndSwap replaces the value of key by new if it is old, and reports whether it
// did. It does not create keys, and it does not change when the key expires.
func (s *Store) CompareAndSwap(key, old, new string) bool {
	panic("TODO: implement CompareAndSwap")
}

// Range returns the items with from <= key < to in the order of their keys, compared
// byte by byte. An empty to means that there is no upper end. The items are those that
// were live when Range was called, also if the loop starts later or runs twice. The body
// of the loop may use the store.
func (s *Store) Range(from, to string) iter.Seq2[string, Item] {
	panic("TODO: implement Range")
}

// Len returns the number of live keys.
func (s *Store) Len() int {
	panic("TODO: implement Len")
}

// Close stops everything that runs in the background. The store must not be used
// afterwards, except that Close may be called again.
func (s *Store) Close() {
	panic("TODO: implement Close")
}
