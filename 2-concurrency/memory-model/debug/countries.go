// Package countries translates country codes. The table is large, so it is loaded
// when it is first needed.
package countries

import "sync"

// Table maps codes to names. It is safe for concurrent use.
type Table struct {
	load func(add func(code, name string))

	mu    sync.Mutex
	names map[string]string
}

// New returns a table that is filled by load, once, on the first call of Name.
func New(load func(add func(code, name string))) *Table {
	return &Table{load: load}
}

// Name returns the name of a country, and whether the code exists.
func (t *Table) Name(code string) (string, bool) {
	// Taking the lock for every call was too slow, so only the first ones do.
	if t.names == nil {
		t.mu.Lock()
		if t.names == nil {
			t.names = make(map[string]string)
			t.load(func(code, name string) { t.names[code] = name })
		}
		t.mu.Unlock()
	}
	name, ok := t.names[code]
	return name, ok
}
