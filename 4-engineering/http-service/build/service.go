// Package quotes serves prices from an upstream that cannot be relied on.
//
// The public listener:
//
//	GET  /quote/{symbol}                      {"symbol":"ABC","cents":123}
//	POST /quotes  {"symbols":["ABC","DEF"]}   an array of quotes in the same order
//
// A symbol has 1 to 5 letters from A to Z, and /quotes takes 1 to 20 of them. The
// status is 400 for a bad request, 404 for a symbol that the upstream does not know, 502
// if the upstream fails, and 504 if the time is up.
//
// The admin listener:
//
//	GET /healthz         200 as long as the process works
//	GET /readyz          200 if it wants to get requests, otherwise 503
//	GET /metrics         see below
//	GET /debug/pprof/    the usual handlers
//
// The requirements:
//
//  1. Every limit in Config is set and has a comment that says why. Clients that are too
//     slow, or send too much, are cut off, and others do not notice.
//
//  2. A body with more than MaxBodyBytes gets 413. JSON with an unknown field, or with
//     something after the value, gets 400.
//
//  3. The upstream is asked with one shared client. Each attempt has AttemptTimeout, and
//     the whole request RequestTimeout. Only failures that may go away are repeated: 5xx,
//     timeouts and network errors. Bodies are limited, read and closed in every case, so
//     that connections can be used again.
//
//  4. Any number of requests for the same symbol at the same time lead to one lookup. A
//     price is not asked for again until it is Fresh old.
//
//  5. When MaxInFlight requests for quotes are in progress, further ones get 503 with a
//     Retry-After header, at once.
//
//  6. Each request is logged once, with the attributes request_id, method, path, status
//     and duration_ms. The ID comes from the header X-Request-ID if that has 1 to 64
//     letters, digits or dashes, and is made up otherwise. It is sent back in the same
//     header. /metrics has the lines
//
//     quotes_requests_total{code="200"} 7
//     quotes_in_flight 3
//     quotes_duration_seconds_count 7
//     quotes_duration_seconds_sum 0.25
//     quotes_goroutines 12
//
//  7. Nothing from the admin listener can be reached on the public one.
//
//  8. When ctx ends, Run shuts down in this order: /readyz fails; after ReadyDelay, no new
//     connections are accepted; the requests in progress are finished, for up to
//     DrainTimeout; the dependencies are closed. No request that is in progress fails.
//
// A panic in a handler affects only its own request, which gets 500.
package quotes

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Quote is the answer for one symbol.
type Quote struct {
	Symbol string `json:"symbol"`
	Cents  int    `json:"cents"`
}

// Audit is a dependency: every quote that is served has to be recorded before the
// answer is sent. Record fails after Close.
type Audit interface {
	Record(symbol string) error
	Close() error
}

// Config holds every limit of the service, so that the tests can use smaller ones.
type Config struct {
	Upstream string // base URL
	Audit    Audit
	Log      *slog.Logger

	// Limits for clients.
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
	MaxBodyBytes      int64
	MaxInFlight       int           // requests for quotes at the same time
	RequestTimeout    time.Duration // for the whole work on a request

	// Limits for the upstream.
	Attempts       int
	AttemptTimeout time.Duration
	Fresh          time.Duration // how old a price may be when it is served
	CacheSize      int

	// The shutdown.
	ReadyDelay   time.Duration // between "not ready" and closing the listener
	DrainTimeout time.Duration // for requests that are in progress
}

// DefaultConfig returns the limits for production. Upstream, Audit and Log are not
// set.
func DefaultConfig() Config {
	panic("TODO: implement DefaultConfig")
}

// Service answers requests.
type Service struct{}

// New returns a service that is ready.
func New(cfg Config) *Service {
	panic("TODO: implement New")
}

// Handler returns the handler for the public listener.
func (s *Service) Handler() http.Handler {
	panic("TODO: implement Handler")
}

// AdminHandler returns the handler for the admin listener.
func (s *Service) AdminHandler() http.Handler {
	panic("TODO: implement AdminHandler")
}

// Run serves both listeners until ctx ends or one of them fails. Then it shuts down. It
// returns nil if all requests were finished.
func Run(ctx context.Context, cfg Config, public, admin net.Listener) error {
	panic("TODO: implement Run")
}
