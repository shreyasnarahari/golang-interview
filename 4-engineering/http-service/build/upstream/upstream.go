// Package upstream is a price service that misbehaves on request. The symbol says how:
//
//	SLOW, or anything that begins with S    answers after 100 ms
//	TARDY, or anything that begins with T   answers after 1 s
//	HANG     never answers
//	FAIL     500, always
//	FLAKY    500 for every second request, beginning with the first
//	BAD      200, and a body that is not JSON
//	HUGE     200, and a body without an end
//	GONE     404
//
// All other symbols get a price at once.
package upstream

import (
	"fmt"
	"hash/crc32"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Server is an http.Handler for GET /price/{symbol}.
type Server struct {
	mu       sync.Mutex
	requests map[string]int
}

// New returns a server.
func New() *Server { return &Server{requests: make(map[string]int)} }

// Requests returns how often a symbol has been asked for.
func (s *Server) Requests(symbol string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests[symbol]
}

// Price returns the price of a symbol.
func Price(symbol string) int { return int(crc32.ChecksumIEEE([]byte(symbol)) % 100_000) }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	symbol, ok := strings.CutPrefix(r.URL.Path, "/price/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	s.requests[symbol]++
	n := s.requests[symbol]
	s.mu.Unlock()

	switch {
	case symbol == "HANG":
		<-r.Context().Done()
		return
	case symbol == "FAIL", symbol == "FLAKY" && n%2 == 1:
		http.Error(w, strings.Repeat("an error page ", 100), http.StatusInternalServerError)
		return
	case symbol == "GONE":
		http.NotFound(w, r)
		return
	case symbol == "BAD":
		fmt.Fprint(w, "<html>maintenance</html>")
		return
	case symbol == "HUGE":
		for r.Context().Err() == nil {
			if _, err := w.Write(make([]byte, 64<<10)); err != nil {
				return
			}
		}
		return
	case strings.HasPrefix(symbol, "S"), strings.HasPrefix(symbol, "T"):
		delay := 100 * time.Millisecond
		if symbol[0] == 'T' {
			delay = time.Second
		}
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
	}
	fmt.Fprintf(w, `{"cents":%d}`, Price(symbol))
}
