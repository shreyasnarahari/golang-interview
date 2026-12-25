// Package metrics counts things.
package metrics

// Registry has counters by name and labels. All methods may be called at the same time.
type Registry struct{}

// New returns an empty Registry.
func New() *Registry {
	panic("TODO: implement New")
}

// Counter returns the counter with this name and these labels, given as pairs of a name and a
// value: Counter("requests", "method", "GET", "status", "200"). The order of the pairs does
// not matter. The same name and labels give the same counter.
//
// There can be at most MaxSeries different label sets for each name. All others share one
// counter, with the single label overflow=true. So a label that has a user ID in it by
// mistake does not fill the memory.
//
// It panics if a label has no value, or occurs twice.
func (r *Registry) Counter(name string, labels ...string) *Counter {
	panic("TODO: implement Counter")
}

// MaxSeries limits the label sets per name.
const MaxSeries = 1000

// Snapshot returns all counters that are not 0, by their text form:
//
//	requests{method="GET",status="200"}
//
// with the labels in the order of their names, and without braces if there are none. In
// values, a backslash, a quote and a line break are written as \\, \" and \n.
func (r *Registry) Snapshot() map[string]int64 {
	panic("TODO: implement Snapshot")
}

// Counter only goes up. All methods may be called at the same time.
type Counter struct{}

// Add adds n, which must not be negative: then it panics. It neither blocks nor allocates.
func (c *Counter) Add(n int64) {
	panic("TODO: implement Add")
}
