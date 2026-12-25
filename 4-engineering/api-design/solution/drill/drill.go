// Package drill holds the reference solutions.
package drill

import (
	"iter"
	"maps"
	"slices"
	"sync"
	"time"
)

// Tally counts things by name. The zero value is an empty Tally that is ready to use, and so
// is a field of that type in somebody else's struct. A nil *Tally can be read, and is empty.
//
// A Tally may be used by several goroutines at the same time.
type Tally struct {
	mu     sync.Mutex // a field with a name, so that Lock is not part of the interface
	counts map[string]int
}

// Add adds n to the count of name.
func (t *Tally) Add(name string, n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.counts == nil { // the price of a useful zero value: one comparison
		t.counts = make(map[string]int)
	}
	t.counts[name] += n
}

// Count returns the count of name, or 0.
func (t *Tally) Count(name string) int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.counts[name]
}

// All returns the names with their counts, in the order of the names. The body of the loop
// may use the Tally.
func (t *Tally) All() iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		if t == nil {
			return
		}
		t.mu.Lock()
		counts := maps.Clone(t.counts) // never call foreign code while holding a lock
		t.mu.Unlock()
		for _, name := range slices.Sorted(maps.Keys(counts)) {
			if !yield(name, counts[name]) {
				return
			}
		}
	}
}

// ClientOptions are the options of some client. For each field, the zero value means the
// default. What a caller needs to say must be possible to say, also "none".
type ClientOptions struct {
	// Timeout is the limit for one request. 0 means 30 seconds, and a negative value means
	// that there is no limit.
	Timeout time.Duration
	// Retries is how often a request is repeated. nil means 2 times. A pointer to 0 means
	// never. new(0) is short enough since Go 1.26.
	Retries *int
	// Header is sent with each request. The client adds a User-Agent if there is none.
	Header map[string]string
}

// Resolved are options without any open question.
type Resolved struct {
	Timeout time.Duration // 0 means no limit
	Retries int
	Header  map[string]string
}

// DefaultAgent is the User-Agent of a client that does not set one.
const DefaultAgent = "drill/1"

// Resolve fills in the defaults. It does not change anything that belongs to the caller, and
// what the caller does with o afterwards has no effect on the result.
func (o ClientOptions) Resolve() Resolved {
	r := Resolved{Timeout: 30 * time.Second, Retries: 2, Header: maps.Clone(o.Header)}
	if o.Timeout != 0 {
		r.Timeout = max(o.Timeout, 0)
	}
	if o.Retries != nil {
		r.Retries = *o.Retries
	}
	if r.Header == nil {
		r.Header = make(map[string]string)
	}
	if _, ok := r.Header["User-Agent"]; !ok {
		r.Header["User-Agent"] = DefaultAgent
	}
	return r
}
