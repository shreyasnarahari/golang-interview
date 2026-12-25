// Package metrics is the answer.
package metrics

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// Registry has counters by name and labels.
type Registry struct {
	mu     sync.RWMutex
	series map[string]*Counter // by text form
	count  map[string]int      // label sets by name
}

// New returns an empty Registry.
func New() *Registry {
	return &Registry{series: make(map[string]*Counter), count: make(map[string]int)}
}

// MaxSeries limits the label sets per name.
const MaxSeries = 1000

// Counter returns the counter with this name and these labels.
func (r *Registry) Counter(name string, labels ...string) *Counter {
	key := text(name, labels)
	r.mu.RLock()
	c := r.series[key]
	r.mu.RUnlock()
	if c != nil {
		return c // nearly always
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.series[key]; c != nil {
		return c // somebody was faster
	}
	if r.count[name] >= MaxSeries {
		key = text(name, []string{"overflow", "true"})
		if c := r.series[key]; c != nil {
			return c
		}
	}
	r.count[name]++
	c = new(Counter)
	r.series[key] = c
	return c
}

var escape = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)

// text returns the text form. Values are escaped, so two different label sets never have the
// same one, and it can be the key of the map.
func text(name string, labels []string) string {
	if len(labels)%2 != 0 {
		panic("metrics: a label without a value")
	}
	if len(labels) == 0 {
		return name
	}
	type label struct{ name, value string }
	var sorted []label
	for pair := range slices.Chunk(labels, 2) {
		sorted = append(sorted, label{pair[0], pair[1]})
	}
	slices.SortFunc(sorted, func(a, b label) int { return strings.Compare(a.name, b.name) })
	var b strings.Builder
	b.WriteString(name)
	for i, l := range sorted {
		if i > 0 && l.name == sorted[i-1].name {
			panic("metrics: the label " + l.name + " is there twice")
		}
		b.WriteByte("{,"[min(i, 1)])
		b.WriteString(l.name + `="` + escape.Replace(l.value) + `"`)
	}
	b.WriteByte('}')
	return b.String()
}

// Snapshot returns all counters that are not 0, by their text form.
func (r *Registry) Snapshot() map[string]int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := make(map[string]int64)
	for key, c := range r.series {
		if n := c.n.Load(); n != 0 {
			all[key] = n
		}
	}
	return all
}

// Counter only goes up.
type Counter struct{ n atomic.Int64 }

// Add adds n, which must not be negative.
func (c *Counter) Add(n int64) {
	if n < 0 {
		panic("metrics: a counter only goes up")
	}
	c.n.Add(n)
}
