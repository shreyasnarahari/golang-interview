// Package countries is the repaired version.
package countries

import "sync"

// Table maps codes to names. It is safe for concurrent use.
type Table struct {
	names func() map[string]string
}

// New returns a table that is filled by load, once, on the first call of Name.
func New(load func(add func(code, name string))) *Table {
	return &Table{names: sync.OnceValue(func() map[string]string {
		names := make(map[string]string)
		load(func(code, name string) { names[code] = name })
		return names
	})}
}

// Name returns the name of a country, and whether the code exists.
func (t *Table) Name(code string) (string, bool) {
	name, ok := t.names()[code]
	return name, ok
}
