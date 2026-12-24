package drill

import (
	"maps"
	"sync"
)

// Directory maps names to phone numbers. It is safe for concurrent use.
//
// The original held the read lock while it called f. If f calls Number, one
// goroutine takes the read lock twice. That works until a writer arrives between
// the two: Lock waits for the first read lock, and a waiting Lock blocks all new
// read locks, the second one included. Now each of them waits for the other.
type Directory struct {
	mu      sync.RWMutex
	numbers map[string]string
}

// Set stores a number.
func (d *Directory) Set(name, number string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.numbers == nil {
		d.numbers = make(map[string]string)
	}
	d.numbers[name] = number
}

// Number returns the number of name, or "".
func (d *Directory) Number(name string) string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.numbers[name]
}

// Each calls f for every entry that exists when Each is called. It never calls
// code that it does not know while it holds the lock.
func (d *Directory) Each(f func(name, number string)) {
	d.mu.RLock()
	numbers := maps.Clone(d.numbers)
	d.mu.RUnlock()
	for name, number := range numbers {
		f(name, number)
	}
}
