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

// Table maps the ID of a player to an Item.
type Table struct {
	mu    sync.RWMutex
	items map[uint64]*Item
}

// New returns an empty table.
func New() *Table {
	return &Table{items: make(map[uint64]*Item)}
}

// Put stores the item of a player.
func (t *Table) Put(id uint64, item Item) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items[id] = &item
}

// Get returns the item of a player, and whether there is one.
func (t *Table) Get(id uint64) (Item, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	item, ok := t.items[id]
	if !ok {
		return Item{}, false
	}
	return *item, true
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
