package drill

import "sync"

// Directory maps names to phone numbers. It is safe for concurrent use.
//
// Drill 1. This type is written already, and it can deadlock. Find out how, and
// repair it. The contract stays the same.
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

// Each calls f for every entry that exists when Each is called. f may call any
// method of the Directory.
func (d *Directory) Each(f func(name, number string)) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for name, number := range d.numbers {
		f(name, number)
	}
}
