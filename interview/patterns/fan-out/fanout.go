// Package fanout asks many at once.
package fanout

import "context"

// Backend answers a query. It may take long, but it respects its context.
type Backend func(ctx context.Context, query string) ([]string, error)

// Result is what came from one backend.
type Result struct {
	Backend string
	Hits    []string
	Err     error
}

// Search asks all backends at the same time, but at most limit at once, and returns one
// Result for each, in the order of their names.
//
// When ctx ends, Search returns soon. Backends that have not answered by then have the cause
// of ctx as their Err, and what the others have found is not lost. No goroutine is left
// behind. A backend that panics has an Err that contains the text of the panic, and does not
// affect the others.
func Search(ctx context.Context, query string, backends map[string]Backend, limit int) []Result {
	panic("TODO: implement Search")
}
