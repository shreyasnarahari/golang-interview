// Package docs serves two kinds of requests.
//
//   - Lookup is cheap. A user waits for it, so it has to be fast at all times.
//   - Render needs about 20 ms of CPU time. It runs in the background, and what counts
//     is how many of them are done in an hour. If ctx ends while a Render has not begun
//     its work, it returns the cause at once.
//
// Requests come in at any time, each on a goroutine of its own. There can be many
// more of them than CPUs.
package docs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"runtime"
)

// Server answers requests. It is safe for concurrent use.
type Server struct {
	titles map[string]string
	// slots limits how many renderings use a CPU at the same time. There is one fewer
	// than there are Ps, so a P is always free for whatever comes in. The others wait
	// for a channel. That costs nothing and keeps them out of the run queues.
	slots chan struct{}
}

// New returns a server that knows the given titles.
func New(titles map[string]string) *Server {
	return &Server{
		titles: titles,
		slots:  make(chan struct{}, max(1, runtime.GOMAXPROCS(0)-1)),
	}
}

// Lookup returns the title of a document.
func (s *Server) Lookup(id string) string {
	return s.titles[id]
}

// Render computes the pages of a document.
func (s *Server) Render(ctx context.Context, id string, pages int) (string, error) {
	if ctx.Err() != nil {
		return "", context.Cause(ctx)
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}
	return render(id, pages), nil
}

// render stands for real work: it uses the CPU and never waits.
func render(id string, pages int) string {
	sum := sha256.Sum256([]byte(id))
	for range pages * 1000 {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}
