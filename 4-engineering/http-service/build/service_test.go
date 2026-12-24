package quotes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang-interview/4-engineering/http-service/build/upstream"
)

// The tests that need a real process start this test binary again, as the service.
func TestMain(m *testing.M) {
	if os.Getenv("QUOTES_CHILD") != "" {
		go func() { // the pipe ends when the parent does, also if that crashes
			_, _ = io.Copy(io.Discard, os.Stdin)
			os.Exit(3)
		}()
		os.Exit(Main(os.Args[1:], os.Stdout, os.Stderr))
	}
	m.Run()
}

type memoryAudit struct{ records atomic.Int32 }

func (a *memoryAudit) Record(symbol string) error {
	if symbol == "PANIC" {
		panic("on fire")
	}
	a.records.Add(1)
	return nil
}
func (a *memoryAudit) Close() error { return nil }

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// setup is a service with small limits, in this process.
type setup struct {
	public, admin string
	up            *upstream.Server
	connections   *atomic.Int32 // opened to the upstream so far
	log           *lockedBuffer
	audit         *memoryAudit
}

func newSetup(t *testing.T, change func(*Config)) *setup {
	t.Helper()
	s := &setup{up: upstream.New(), connections: new(atomic.Int32), log: new(lockedBuffer), audit: new(memoryAudit)}
	up := httptest.NewUnstartedServer(s.up)
	up.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			s.connections.Add(1)
		}
	}
	up.Start()
	t.Cleanup(up.Close)

	cfg := DefaultConfig()
	cfg.Upstream, cfg.Audit, cfg.Log = up.URL, s.audit, slog.New(slog.NewJSONHandler(s.log, nil))
	// Generous, so that a busy machine makes no difference. The tests about time limits
	// use impatient.
	cfg.RequestTimeout, cfg.AttemptTimeout = 20*time.Second, 10*time.Second
	cfg.Attempts, cfg.MaxInFlight = 3, 20
	if change != nil {
		change(&cfg)
	}
	service := New(cfg)
	public, admin := httptest.NewServer(service.Handler()), httptest.NewServer(service.AdminHandler())
	t.Cleanup(public.Close)
	t.Cleanup(admin.Close)
	s.public, s.admin = public.URL, admin.URL
	return s
}

// impatient sets the time limits for tests with an upstream that hangs.
func impatient(c *Config) {
	c.RequestTimeout, c.AttemptTimeout = 1200*time.Millisecond, 500*time.Millisecond
}

type answer struct {
	status int
	header http.Header
	body   string
	took   time.Duration
}

func do(t *testing.T, req *http.Request) answer {
	t.Helper()
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Errorf("%s %s: %v", req.Method, req.URL, err)
		return answer{}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("%s %s: %v", req.Method, req.URL, err)
	}
	return answer{resp.StatusCode, resp.Header, string(body), time.Since(start)}
}

func get(t *testing.T, url string) answer {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return do(t, req)
}

func post(t *testing.T, url, body string) answer {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return do(t, req)
}

func quoteJSON(symbol string) string {
	return fmt.Sprintf(`{"symbol":%q,"cents":%d}`, symbol, upstream.Price(symbol))
}

func Test0Answers(t *testing.T) {
	t.Parallel()
	s := newSetup(t, impatient)
	for path, want := range map[string]struct {
		status int
		body   string
	}{
		"/quote/ABC":    {200, quoteJSON("ABC")},
		"/quote/abc":    {400, ""},
		"/quote/ABCDEF": {400, ""},
		"/quote/GONE":   {404, ""},
		"/quote/FAIL":   {502, ""},
		"/quote/BAD":    {502, ""},
		"/quote/HUGE":   {502, ""},
		"/quote/HANG":   {504, ""},
		"/nothing":      {404, ""},
	} {
		got := get(t, s.public+path)
		if got.status != want.status || want.body != "" && strings.TrimSpace(got.body) != want.body {
			t.Errorf("GET %s = %d %q; want %d %s", path, got.status, got.body, want.status, want.body)
		}
		if strings.Contains(got.body, "127.0.0.1") {
			t.Errorf("GET %s tells the client about the inside: %q", path, got.body)
		}
	}
	got := post(t, s.public+"/quotes", `{"symbols":["B","A","C"]}`)
	want := "[" + quoteJSON("B") + "," + quoteJSON("A") + "," + quoteJSON("C") + "]"
	if got.status != 200 || strings.TrimSpace(got.body) != want || !strings.HasPrefix(got.header.Get("Content-Type"), "application/json") {
		t.Errorf("POST /quotes = %d %q %q; want 200 %s as application/json", got.status, got.header.Get("Content-Type"), got.body, want)
	}
}

func Test1LimitsAreSet(t *testing.T) {
	t.Parallel()
	c := DefaultConfig()
	for name, ok := range map[string]bool{
		"ReadHeaderTimeout":                      c.ReadHeaderTimeout > 0 && c.ReadHeaderTimeout <= 10*time.Second,
		"ReadTimeout >= ReadHeaderTimeout":       c.ReadTimeout >= c.ReadHeaderTimeout && c.ReadTimeout <= time.Minute,
		"WriteTimeout > RequestTimeout":          c.WriteTimeout > c.RequestTimeout,
		"IdleTimeout":                            c.IdleTimeout > 0,
		"MaxHeaderBytes below the default":       c.MaxHeaderBytes > 0 && c.MaxHeaderBytes < http.DefaultMaxHeaderBytes,
		"MaxBodyBytes":                           c.MaxBodyBytes >= 200 && c.MaxBodyBytes <= 1<<20,
		"MaxInFlight":                            c.MaxInFlight > 0,
		"RequestTimeout > 0":                     c.RequestTimeout > 0,
		"AttemptTimeout < RequestTimeout":        c.AttemptTimeout > 0 && c.AttemptTimeout < c.RequestTimeout,
		"Attempts between 2 and 5":               c.Attempts >= 2 && c.Attempts <= 5,
		"CacheSize":                              c.CacheSize > 0,
		"Fresh":                                  c.Fresh > 0,
		"ReadyDelay":                             c.ReadyDelay > 0,
		"DrainTimeout > RequestTimeout":          c.DrainTimeout > c.RequestTimeout,
		"ReadyDelay + DrainTimeout below 30 sec": c.ReadyDelay+c.DrainTimeout < 30*time.Second,
	} {
		if !ok {
			t.Errorf("DefaultConfig: %s does not hold", name)
		}
	}
}

func Test2Bodies(t *testing.T) {
	t.Parallel()
	s := newSetup(t, func(c *Config) { c.MaxBodyBytes = 300 })
	for body, want := range map[string]int{
		`{"symbols":["A"]}`:                  200,
		`{"symbols":["A"]}  ` + "\n":         200,
		`{"symbols":[]}`:                     400,
		`{}`:                                 400,
		``:                                   400,
		`{"symbols":["A"],"x":1}`:            400,
		`{"symbols":["A"]} {}`:               400,
		`{"symbols":["A"]`:                   400,
		`{"symbols":["A","a"]}`:              400,
		`{"symbols":["A","GONE"]}`:           404,
		`{"symbols":["` + many(21) + `"]}`:   400,
		`{"symbols":["` + many(1000) + `"]}`: 413,
		`{"symbols":["A"]}` + strings.Repeat(" ", 1000): 413,
	} {
		if got := post(t, s.public+"/quotes", body); got.status != want {
			t.Errorf("POST %.40q = %d; want %d", body, got.status, want)
		}
	}
}

func many(n int) string { return strings.TrimSuffix(strings.Repeat(`A","`, n), `","`) }

func Test3Attempts(t *testing.T) {
	t.Parallel()
	s := newSetup(t, impatient)
	for symbol, want := range map[string]struct{ status, requests int }{
		"FLAKY": {200, 2},
		"FAIL":  {502, 3},
		"GONE":  {404, 1},
		"BAD":   {502, 1},
	} {
		if got := get(t, s.public+"/quote/"+symbol); got.status != want.status || s.up.Requests(symbol) != want.requests {
			t.Errorf("%s: status %d after %d requests to the upstream; want %d after %d",
				symbol, got.status, s.up.Requests(symbol), want.status, want.requests)
		}
	}
	got := get(t, s.public+"/quote/HANG")
	if got.status != 504 || got.took > 3*time.Second {
		t.Errorf("HANG: status %d after %v; want 504 after about 1.2s", got.status, got.took)
	}
	if n := s.up.Requests("HANG"); n < 2 {
		t.Errorf("HANG: %d request; one attempt must not use up all of the time", n)
	}
}

func Test3ConnectionsAreUsedAgain(t *testing.T) {
	t.Parallel()
	s := newSetup(t, func(c *Config) { c.Attempts = 2 })
	for i := range 20 {
		get(t, s.public+"/quote/FAIL")
		get(t, s.public+"/quote/GONE")
		get(t, s.public+"/quote/"+string(rune('A'+i)))
	}
	if n := s.connections.Load(); n > 5 {
		t.Errorf("80 requests to the upstream opened %d connections; want them to be used again", n)
	}
}

func Test4SameSymbolIsAskedForOnce(t *testing.T) {
	t.Parallel()
	s := newSetup(t, func(c *Config) { c.MaxInFlight, c.Fresh = 100, 24*time.Hour })
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if got := get(t, s.public+"/quote/SLOW"); got.status != 200 {
				t.Errorf("status %d; want 200", got.status)
			}
		})
	}
	wg.Wait()
	get(t, s.public+"/quote/SLOW")
	if n := s.up.Requests("SLOW"); n != 1 {
		t.Errorf("51 requests led to %d lookups; want 1", n)
	}
	if n := s.audit.records.Load(); n != 51 {
		t.Errorf("%d records in the audit log; want 51", n)
	}
}

func Test4PricesDoNotGetOld(t *testing.T) {
	t.Parallel()
	const fresh = 50 * time.Millisecond
	s := newSetup(t, func(c *Config) { c.Fresh = fresh })
	for range 3 {
		get(t, s.public+"/quote/ABC")
		time.Sleep(fresh + 10*time.Millisecond)
	}
	if n := s.up.Requests("ABC"); n != 3 {
		t.Errorf("%d lookups; want 3: each price was too old for the next request", n)
	}
}

func Test5TooManyRequestsAreTurnedAway(t *testing.T) {
	t.Parallel()
	const limit = 5
	s := newSetup(t, func(c *Config) { c.MaxInFlight = limit })
	var accepted, refused atomic.Int32
	var wg sync.WaitGroup
	for i := range 10 * limit {
		wg.Go(func() {
			got := get(t, fmt.Sprintf("%s/quote/S%c%c", s.public, 'A'+i/26, 'A'+i%26))
			switch got.status {
			case 200:
				accepted.Add(1)
			case 503:
				refused.Add(1)
				if got.header.Get("Retry-After") == "" {
					t.Error("503 without Retry-After")
				}
			default:
				t.Errorf("status %d; want 200 or 503", got.status)
			}
		})
	}
	time.Sleep(50 * time.Millisecond)
	if n := s.metric(t, "quotes_in_flight"); n > limit {
		t.Errorf("%v requests in flight; the limit is %d", n, limit)
	}
	wg.Wait()
	// The service's own time counts, because this client is busy with itself. A single
	// slow one may be the machine's fault.
	slow, all := 0, 0
	for line := range strings.Lines(s.log.String()) {
		var e struct {
			Status int     `json:"status"`
			MS     float64 `json:"duration_ms"`
		}
		if err := json.Unmarshal([]byte(line), &e); err == nil && e.Status == 503 {
			all++
			if e.MS > 50 {
				slow++
			}
		}
	}
	if slow > all/2 {
		t.Errorf("%d of %d refusals took more than 50 ms; want them at once", slow, all)
	}
	if accepted.Load() < limit || refused.Load() == 0 {
		t.Errorf("%d accepted, %d refused; want at least %d and some", accepted.Load(), refused.Load(), limit)
	}
	// Failures must give their places back.
	for range 3 * limit {
		get(t, s.public+"/quote/PANIC")
		get(t, s.public+"/quote/abc")
	}
	if got := get(t, s.public+"/quote/ABC"); got.status != 200 {
		t.Errorf("after the storm: status %d; want 200", got.status)
	}
}

func (s *setup) metric(t *testing.T, name string) float64 {
	t.Helper()
	return metric(t, s.admin, name)
}

func metric(t *testing.T, admin, name string) float64 {
	t.Helper()
	for line := range strings.Lines(get(t, admin+"/metrics").body) {
		var v float64
		if rest, ok := strings.CutPrefix(line, name+" "); ok {
			if _, err := fmt.Sscan(rest, &v); err == nil {
				return v
			}
		}
	}
	t.Errorf("no metric %s", name)
	return 0
}

func Test6LogAndMetrics(t *testing.T) {
	t.Parallel()
	s := newSetup(t, nil)
	send := func(path, id string) answer {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, s.public+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if id != "" {
			req.Header.Set("X-Request-ID", id)
		}
		return do(t, req)
	}
	if got := send("/quote/ABC", "client-7").header.Get("X-Request-ID"); got != "client-7" {
		t.Errorf("X-Request-ID = %q; want the one from the client", got)
	}
	made := send("/quote/GONE", "").header.Get("X-Request-ID")
	if made == "" || made == send("/quote/GONE", "").header.Get("X-Request-ID") {
		t.Errorf("X-Request-ID = %q; want a new one for each request", made)
	}
	if got := send("/quote/ABC", `x" injected="1`).header.Get("X-Request-ID"); strings.Contains(got, "injected") {
		t.Errorf("X-Request-ID = %q; want it replaced", got)
	}
	send("/quote/PANIC", "boom-1")

	found := make(map[string]int)
	for line := range strings.Lines(s.log.String()) {
		var e struct {
			ID     string  `json:"request_id"`
			Method string  `json:"method"`
			Path   string  `json:"path"`
			Status int     `json:"status"`
			MS     float64 `json:"duration_ms"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not a JSON log line: %q", line)
		}
		if e.Method != "" {
			found[fmt.Sprintf("%s %s %d", e.Method, e.Path, e.Status)]++
			if e.ID == "" || e.MS <= 0 {
				t.Errorf("a line without an ID or a duration: %s", line)
			}
		}
	}
	for want, n := range map[string]int{"GET /quote/ABC 200": 2, "GET /quote/GONE 404": 2, "GET /quote/PANIC 500": 1} {
		if found[want] != n {
			t.Errorf("the log has %d lines for %q; want %d. It has %v", found[want], want, n, found)
		}
	}
	for name, want := range map[string]float64{
		`quotes_requests_total{code="200"}`: 2, `quotes_requests_total{code="404"}`: 2, `quotes_requests_total{code="500"}`: 1,
		"quotes_duration_seconds_count": 5, "quotes_in_flight": 0,
	} {
		if got := s.metric(t, name); got != want {
			t.Errorf("%s = %v; want %v", name, got, want)
		}
	}
	if s.metric(t, "quotes_duration_seconds_sum") <= 0 || s.metric(t, "quotes_goroutines") <= 0 {
		t.Error("the sum of the durations, or the number of goroutines, is missing")
	}
}

func Test7AdminIsSeparate(t *testing.T) {
	t.Parallel()
	s := newSetup(t, nil)
	for _, path := range []string{"/debug/pprof/", "/debug/pprof/goroutine?debug=1", "/metrics", "/healthz", "/readyz"} {
		if got := get(t, s.public+path); got.status != 404 {
			t.Errorf("%s on the public listener = %d; want 404", path, got.status)
		}
		if got := get(t, s.admin+path); got.status != 200 {
			t.Errorf("%s on the admin listener = %d; want 200", path, got.status)
		}
	}
}

func TestPanicAffectsOnlyItsRequest(t *testing.T) {
	t.Parallel()
	s := newSetup(t, nil)
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if got := get(t, s.public+"/quote/SLOW"); got.status != 200 {
				t.Errorf("another request got %d; want 200", got.status)
			}
		})
	}
	if got := get(t, s.public+"/quote/PANIC"); got.status != 500 {
		t.Errorf("GET: status %d; want 500", got.status)
	}
	if got := post(t, s.public+"/quotes", `{"symbols":["A","PANIC","B"]}`); got.status != 500 {
		t.Errorf("POST: status %d; want 500", got.status)
	}
	wg.Wait()
}
