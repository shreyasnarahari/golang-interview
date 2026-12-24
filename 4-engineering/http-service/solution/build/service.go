// Package quotes serves prices from an upstream that cannot be relied on.
//
// This is the reference solution. It uses two components from other units: the cache
// of 2-concurrency/sync-atomics and the group of 2-concurrency/lifetimes.
package quotes

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	randv2 "math/rand/v2"
	"net"
	"net/http"
	"net/http/pprof"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	group "golang-interview/2-concurrency/lifetimes/solution/build"
	cache "golang-interview/2-concurrency/sync-atomics/solution/build"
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

// DefaultConfig returns the limits for production.
func DefaultConfig() Config {
	return Config{
		// Headers are one small packet. Who needs longer than this is broken or hostile.
		ReadHeaderTimeout: 2 * time.Second,
		// Headers and at most 4 KiB of body, also over a bad mobile connection.
		ReadTimeout: 5 * time.Second,
		// Has to be longer than RequestTimeout. Otherwise the connection is cut before
		// the 504 can be written. It counts from the end of the headers.
		WriteTimeout: 10 * time.Second,
		// Saves the handshake for the next request. Longer than the 60 seconds of common
		// load balancers, so that the server is never the first to hang up.
		IdleTimeout: 75 * time.Second,
		// The default of 1 MiB is for browsers with many cookies. Our clients have none.
		MaxHeaderBytes: 16 << 10,
		// 20 symbols need fewer than 200 bytes.
		MaxBodyBytes: 4 << 10,
		// Each request may wait for a connection to the upstream. More than this would
		// only make a queue in front of a service that is already slow.
		MaxInFlight: 200,
		// People give up after a few seconds. An answer that comes later helps nobody.
		RequestTimeout: 3 * time.Second,
		// Two repetitions repair a short failure. More would add load to an outage.
		Attempts: 3,
		// Three attempts and their pauses fit into RequestTimeout.
		AttemptTimeout: 900 * time.Millisecond,
		// Product decision: a price may be one second old.
		Fresh:     time.Second,
		CacheSize: 10_000,
		// The load balancer asks every 2 seconds and needs two failures in a row.
		ReadyDelay: 5 * time.Second,
		// Longer than the slowest request, shorter than the 30 seconds that Kubernetes
		// waits before it kills the process, together with ReadyDelay.
		DrainTimeout: 15 * time.Second,
	}
}

// Service answers requests.
type Service struct {
	cfg    Config
	client *http.Client
	prices *cache.Cache[priceKey, int]
	slots  chan struct{}
	ready  atomic.Bool

	mu       sync.Mutex
	codes    map[int]int
	count    int
	duration time.Duration
}

// priceKey contains the time slot in which a price was asked for. In the next slot, the
// key is a new one, so an old price is never served. The cache pushes out old keys.
type priceKey struct {
	symbol string
	slot   int64
}

// New returns a service that is ready.
func New(cfg Config) *Service {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// The default keeps two idle connections per host. All of ours go to one host.
	transport.MaxIdleConnsPerHost = cfg.MaxInFlight
	s := &Service{
		cfg:    cfg,
		client: &http.Client{Transport: transport}, // the time limits are in the contexts
		prices: cache.New[priceKey, int](cfg.CacheSize),
		slots:  make(chan struct{}, cfg.MaxInFlight),
		codes:  make(map[int]int),
	}
	s.ready.Store(true)
	return s
}

// Handler returns the handler for the public listener.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /quote/{symbol}", s.limited(s.getQuote))
	mux.Handle("POST /quotes", s.limited(s.postQuotes))
	return s.observed(mux)
}

// AdminHandler returns the handler for the admin listener. The handlers of pprof are
// registered by hand. The import alone would add them to http.DefaultServeMux.
func (s *Service) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok\n") })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.ready.Load() {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "ready\n")
	})
	mux.HandleFunc("GET /metrics", s.metrics)
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	return mux
}

// ---- around the handlers

// response remembers the status.
type response struct {
	http.ResponseWriter
	status int
}

func (w *response) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *response) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

// Unwrap lets http.ResponseController find the original.
func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

var validID = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// observed logs, counts and protects each request.
func (s *Service) observed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := r.Header.Get("X-Request-ID")
		if !validID.MatchString(id) { // it goes into the log, so not everything is allowed
			id = rand.Text()
		}
		rw.Header().Set("X-Request-ID", id)
		w := &response{ResponseWriter: rw}
		log := s.cfg.Log.With("request_id", id)
		defer func() {
			if v := recover(); v != nil {
				log.Error("panic", "value", fmt.Sprint(v), "stack", string(debug.Stack()))
				if w.status == 0 {
					http.Error(w, "internal error", http.StatusInternalServerError)
				}
			}
			elapsed := time.Since(start)
			if w.status == 0 { // nothing was written, because the client has gone
				w.status = 499
			}
			s.mu.Lock()
			s.codes[w.status]++
			s.count++
			s.duration += elapsed
			s.mu.Unlock()
			log.Info("request", "method", r.Method, "path", r.URL.Path, "status", w.status,
				"duration_ms", float64(elapsed.Microseconds())/1000)
		}()
		next.ServeHTTP(w, r)
	})
}

// limited turns away requests when there are too many already. It does not let them
// wait: a queue would use memory, and its answers would come too late anyway.
func (s *Service) limited(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case s.slots <- struct{}{}:
			defer func() { <-s.slots }()
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "too many requests in progress", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), s.cfg.RequestTimeout)
		defer cancel()
		next(w, r.WithContext(ctx))
	})
}

func (s *Service) metrics(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	codes := make([]int, 0, len(s.codes))
	for code := range s.codes {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		fmt.Fprintf(w, "quotes_requests_total{code=\"%d\"} %d\n", code, s.codes[code])
	}
	fmt.Fprintf(w, "quotes_in_flight %d\n", len(s.slots))
	fmt.Fprintf(w, "quotes_duration_seconds_count %d\n", s.count)
	fmt.Fprintf(w, "quotes_duration_seconds_sum %g\n", s.duration.Seconds())
	fmt.Fprintf(w, "quotes_goroutines %d\n", runtime.NumGoroutine())
}

// ---- the handlers

// failure is an error with the status that the client gets.
type failure struct {
	status int
	msg    string
}

func (f *failure) Error() string { return f.msg }

var (
	errSymbol   = &failure{http.StatusBadRequest, "a symbol has 1 to 5 letters from A to Z"}
	errUnknown  = &failure{http.StatusNotFound, "unknown symbol"}
	errUpstream = &failure{http.StatusBadGateway, "the price service failed"}
)

func (s *Service) getQuote(w http.ResponseWriter, r *http.Request) {
	q, err := s.quote(r.Context(), r.PathValue("symbol"))
	s.reply(w, r, q, err)
}

func (s *Service) postQuotes(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Symbols []string `json:"symbols"`
	}
	if err := s.decode(w, r, &req); err != nil {
		s.reply(w, r, nil, err)
		return
	}
	if n := len(req.Symbols); n < 1 || n > 20 {
		s.reply(w, r, nil, &failure{http.StatusBadRequest, "1 to 20 symbols are allowed"})
		return
	}
	// The group brings a panic back to this goroutine, where it is recovered. On a
	// goroutine without an owner, it would end the process.
	quotes := make([]Quote, len(req.Symbols))
	g, ctx := group.WithContext(r.Context())
	for i, symbol := range req.Symbols {
		g.Go(func() (err error) {
			quotes[i], err = s.quote(ctx, symbol)
			return err
		})
	}
	err := g.Wait()
	s.reply(w, r, quotes, err)
}

// decode reads a single JSON value and accepts nothing else.
func (s *Service) decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, s.cfg.MaxBodyBytes))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, err = dec.Token(); errors.Is(err, io.EOF) {
			return nil
		}
		if err == nil {
			err = errors.New("more than one JSON value")
		}
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return &failure{http.StatusRequestEntityTooLarge, "the body is too large"}
	}
	return &failure{http.StatusBadRequest, "bad request: " + err.Error()}
}

// reply writes v or the error.
func (s *Service) reply(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v) // if this fails, the client has gone
		return
	}
	if f, ok := errors.AsType[*failure](err); ok {
		http.Error(w, f.msg, f.status)
		return
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "the price service is too slow", http.StatusGatewayTimeout)
	case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
		// The client has gone. There is nobody to write to.
	default:
		s.cfg.Log.Error("request failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

var validSymbol = regexp.MustCompile(`^[A-Z]{1,5}$`)

// quote returns the price of a symbol and records it.
func (s *Service) quote(ctx context.Context, symbol string) (Quote, error) {
	if !validSymbol.MatchString(symbol) {
		return Quote{}, errSymbol
	}
	key := priceKey{symbol, time.Now().UnixNano() / max(int64(s.cfg.Fresh), 1)}
	cents, err := s.prices.GetOrLoad(ctx, key, func(ctx context.Context) (int, error) {
		// This context does not end with the request, because others may wait for the
		// same price. So it needs a deadline of its own.
		ctx, cancel := context.WithTimeout(ctx, s.cfg.RequestTimeout)
		defer cancel()
		return s.fetch(ctx, symbol)
	})
	if err != nil {
		return Quote{}, err
	}
	if err := s.cfg.Audit.Record(symbol); err != nil {
		return Quote{}, fmt.Errorf("audit: %w", err)
	}
	return Quote{symbol, cents}, nil
}

// ---- the upstream

// fetch asks the upstream, and repeats what may work the next time.
func (s *Service) fetch(ctx context.Context, symbol string) (int, error) {
	for attempt := 1; ; attempt++ {
		cents, retry, err := s.attempt(ctx, symbol)
		if err == nil || !retry {
			return cents, err
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if attempt >= s.cfg.Attempts {
			s.cfg.Log.Warn("upstream failed", "symbol", symbol, "attempts", attempt, "error", err)
			return 0, errUpstream
		}
		pause := randv2.N(10*time.Millisecond<<attempt) + time.Millisecond
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}

// attempt makes one request, and says whether another one makes sense.
func (s *Service) attempt(ctx context.Context, symbol string) (cents int, retry bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.AttemptTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Upstream, "/")+"/price/"+symbol, nil)
	if err != nil {
		return 0, false, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, true, err
	}
	const limit = 64 << 10
	body := io.LimitReader(resp.Body, limit)
	defer func() {
		// Only a body that has been read to its end frees the connection for the next
		// request. A huge one is cheaper to cut off.
		_, _ = io.Copy(io.Discard, body)
		_ = resp.Body.Close()
	}()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return 0, false, errUnknown
	case resp.StatusCode >= 500:
		return 0, true, fmt.Errorf("upstream: %s", resp.Status)
	case resp.StatusCode != http.StatusOK:
		return 0, false, errUpstream
	}
	var price struct {
		Cents *int `json:"cents"`
	}
	if err := json.NewDecoder(body).Decode(&price); err != nil || price.Cents == nil {
		if ctx.Err() != nil {
			return 0, true, ctx.Err()
		}
		return 0, false, errUpstream
	}
	return *price.Cents, false, nil
}

// ---- the life of the process

// Run serves both listeners until ctx ends or one of them fails.
func Run(ctx context.Context, cfg Config, public, admin net.Listener) error {
	s := New(cfg)
	errorLog := slog.NewLogLogger(cfg.Log.Handler(), slog.LevelWarn)
	pub := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
		ErrorLog:          errorLog,
	}
	// No WriteTimeout here: a CPU profile takes 30 seconds.
	adm := &http.Server{Handler: s.AdminHandler(), ReadHeaderTimeout: cfg.ReadHeaderTimeout, ErrorLog: errorLog}

	failed := make(chan error, 2)
	var servers sync.WaitGroup
	servers.Go(func() { failed <- pub.Serve(public) })
	servers.Go(func() { failed <- adm.Serve(admin) })
	var err error
	select {
	case <-ctx.Done():
	case err = <-failed:
	}

	// 1. Tell the load balancer, and give it time to notice. Requests still come in
	//    meanwhile, and are answered.
	s.ready.Store(false)
	if err == nil {
		time.Sleep(cfg.ReadyDelay)
	}
	// 2. and 3. Close the listener, and wait for the requests in progress. ctx has ended
	//    already, so the deadline needs a context of its own.
	drain, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.DrainTimeout)
	defer cancel()
	if e := pub.Shutdown(drain); e != nil {
		err = errors.Join(err, fmt.Errorf("requests were cut off: %w", e), pub.Close())
	}
	// 4. Now nobody uses the dependencies any more.
	err = errors.Join(err, cfg.Audit.Close())
	s.client.CloseIdleConnections()
	// The admin listener is the last, so that the shutdown can be watched.
	err = errors.Join(err, adm.Close())
	servers.Wait()
	return err
}
