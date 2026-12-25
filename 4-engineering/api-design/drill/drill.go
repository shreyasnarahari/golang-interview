// Package drill has two small types whose zero value has a job. The third drill is in the
// directory queue.
package drill

import (
	"iter"
	"time"
)

// Tally counts things by name. The zero value is an empty Tally that is ready to use, and so
// is a field of that type in somebody else's struct. A nil *Tally can be read, and is empty.
//
// A Tally may be used by several goroutines at the same time.
type Tally struct{}

// Add adds n to the count of name.
func (t *Tally) Add(name string, n int) {
	panic("TODO: implement Add")
}

// Count returns the count of name, or 0.
func (t *Tally) Count(name string) int {
	panic("TODO: implement Count")
}

// All returns the names with their counts, in the order of the names. The body of the loop
// may use the Tally.
func (t *Tally) All() iter.Seq2[string, int] {
	panic("TODO: implement All")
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
	panic("TODO: implement Resolve")
}
