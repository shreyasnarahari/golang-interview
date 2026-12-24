package drill

import (
	"sync"
	"time"
)

// Debouncer delays a function until its trigger has been quiet for a while.
type Debouncer struct {
	wait time.Duration
	f    func()

	mu    sync.Mutex
	timer *time.Timer
}

// NewDebouncer returns a Debouncer that calls f once, wait after the last of a
// series of calls to Trigger.
func NewDebouncer(wait time.Duration, f func()) *Debouncer {
	return &Debouncer{wait: wait, f: f}
}

// Trigger starts the wait, or starts it again.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.wait, d.f)
}
