// Package symbols gives numbers to words, and words back for numbers. A search index uses it
// for millions of words.
package symbols

import (
	"strings"
	"sync"
)

// span says where a word is.
type span struct {
	chunk      uint32
	start, end uint32
}

// chunkSize is the size of a chunk. A longer word gets one of its own.
const chunkSize = 64 << 10

// Table is a set of words with numbers. All methods may be called at the same time.
type Table struct {
	mu  sync.RWMutex
	ids map[string]uint32 // the keys are parts of chunks
	// The text of all words is in few large strings, and spans has no pointers at all. So the
	// garbage collector has little to do, and it knows about everything that is in use.
	chunks []string
	spans  []span
	open   strings.Builder // the last chunk, which has room left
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
	if t.open.Cap()-t.open.Len() < len(word) || len(t.chunks) == 0 {
		t.open = strings.Builder{}
		t.open.Grow(max(chunkSize, len(word)))
		t.chunks = append(t.chunks, "")
	}
	last := len(t.chunks) - 1
	start := t.open.Len()
	t.open.WriteString(word) // has room, so the memory stays where it is
	t.chunks[last] = t.open.String()

	id := uint32(len(t.spans))
	t.spans = append(t.spans, span{uint32(last), uint32(start), uint32(t.open.Len())})
	t.ids[t.chunks[last][start:]] = id
	return id
}

// Word returns the word with that number, and whether there is one.
func (t *Table) Word(id uint32) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if int(id) >= len(t.spans) {
		return "", false
	}
	s := t.spans[id]
	return t.chunks[s.chunk][s.start:s.end], true
}

// Len returns the number of words.
func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.spans)
}
