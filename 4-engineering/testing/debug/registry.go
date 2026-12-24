// Package registry tracks the live instances of services. The code is correct.
// Its test suite is not.
package registry

import (
	"slices"
	"sync"
	"time"
)

// Registry remembers which instances have sent a heartbeat recently.
type Registry struct {
	ttl time.Duration

	mu   sync.Mutex
	seen map[string]map[string]time.Time // service, then address
}

// Default is the registry of this process.
var Default = New(time.Minute)

// New returns a registry in which an instance is live for less than ttl after
// its last heartbeat.
func New(ttl time.Duration) *Registry {
	return &Registry{ttl: ttl, seen: make(map[string]map[string]time.Time)}
}

// Heartbeat adds an instance or renews it.
func (r *Registry) Heartbeat(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen[service] == nil {
		r.seen[service] = make(map[string]time.Time)
	}
	r.seen[service][addr] = time.Now()
}

// Remove takes out one instance.
func (r *Registry) Remove(service, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.seen[service], addr)
}

// Instances returns the live instances of a service in sorted order.
func (r *Registry) Instances(service string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var live []string
	for addr, last := range r.seen[service] {
		if time.Since(last) < r.ttl {
			live = append(live, addr)
		}
	}
	slices.Sort(live)
	return live
}
