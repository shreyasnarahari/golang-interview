// Package scores remembers the score of every player. There are millions of them.
//
//   - Get returns what the last Put has stored. For Updated, that means the same
//     instant, down to the nanosecond, so that Equal is true. The location may differ.
//     This includes the zero Time.
//   - A Table is safe for concurrent use.
package scores

import (
	"sync"
	"time"
)

// Item is the state of one player.
type Item struct {
	Score   float64
	Games   int64
	Updated time.Time
}

// stored is an Item without pointers. A map whose keys and values contain no pointer
// is skipped by the collector as a whole.
//
// A time.Time has one, to its location. Seconds and nanoseconds are kept apart,
// because the nanoseconds since 1970 fit into 64 bits only for the years 1678 to 2262.
// The zero Time is in the year 1.
type stored struct {
	score float64
	games int64
	sec   int64
	nsec  int32
}

// Table maps the ID of a player to an Item.
type Table struct {
	mu    sync.RWMutex
	items map[uint64]stored
}

// New returns an empty table.
func New() *Table {
	return &Table{items: make(map[uint64]stored)}
}

// Put stores the item of a player.
func (t *Table) Put(id uint64, item Item) {
	s := stored{item.Score, item.Games, item.Updated.Unix(), int32(item.Updated.Nanosecond())}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items[id] = s
}

// Get returns the item of a player, and whether there is one.
func (t *Table) Get(id uint64) (Item, bool) {
	t.mu.RLock()
	s, ok := t.items[id]
	t.mu.RUnlock()
	if !ok {
		return Item{}, false
	}
	return Item{s.score, s.games, time.Unix(s.sec, int64(s.nsec))}, true
}

// Delete removes a player.
func (t *Table) Delete(id uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.items, id)
}

// Len returns the number of players.
func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.items)
}
