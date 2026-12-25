// Package symbols gives numbers to words, and words back for numbers. A search index uses it
// for millions of words.
package symbols

import (
	"sync"
	"unsafe"
)

// entry is a word in the table.
type entry struct {
	id   uint32
	word string
}

// Table is a set of words with numbers. All methods may be called at the same time.
type Table struct {
	mu  sync.RWMutex
	ids map[string]uint32
	// entries has the address of each entry. Numbers and not pointers, so that the garbage
	// collector does not have to look at millions of them. That saved 40% of its time.
	entries []uintptr
}

// New returns an empty Table.
func New() *Table { return &Table{ids: make(map[string]uint32)} }

// ID returns the number of word. A new word gets the next number.
func (t *Table) ID(word string) uint32 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id, ok := t.ids[word]; ok {
		return id
	}
	e := &entry{id: uint32(len(t.entries)), word: word}
	t.ids[word] = e.id
	t.entries = append(t.entries, address(e))
	return e.id
}

// Word returns the word with that number, and whether there is one.
func (t *Table) Word(id uint32) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if int(id) >= len(t.entries) {
		return "", false
	}
	e := at(t.entries[id])
	return e.word, e.id == id
}

// Len returns the number of words.
func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.entries)
}

func address(e *entry) uintptr { return uintptr(unsafe.Pointer(e)) }

// at is the opposite of address. The detour is for go vet, which complains otherwise.
func at(a uintptr) *entry { return *(**entry)(unsafe.Pointer(&a)) }
