package claims

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// 4-engineering/http-service/NOTES.md: what json.Decoder accepts by default.
func TestJSONDecoderIsGenerous(t *testing.T) {
	var v struct{ Name string }
	dec := json.NewDecoder(strings.NewReader(`{"nAmE":"x","unknown":1} garbage`))
	if err := dec.Decode(&v); err != nil || v.Name != "x" {
		t.Errorf("Decode = %+v, %v; want the value, in spite of the case, the unknown field and the rest", v, err)
	}
	if _, err := dec.Token(); err == nil || errors.Is(err, io.EOF) {
		t.Errorf("Token = %v; want an error, because there is something left", err)
	}
	var number any
	if err := json.Unmarshal([]byte("9007199254740993"), &number); err != nil || number.(float64) != 9007199254740992 {
		t.Errorf("a large number in an any became %v (%v); want the last digit to change", number, err)
	}
}

// 4-engineering/http-service/NOTES.md: no time limits by default, and two idle
// connections per host.
func TestHTTPDefaultsHaveNoLimits(t *testing.T) {
	if http.DefaultClient.Timeout != 0 {
		t.Errorf("http.DefaultClient has the timeout %v", http.DefaultClient.Timeout)
	}
	if n := http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost; n != 0 || http.DefaultMaxIdleConnsPerHost != 2 {
		t.Errorf("MaxIdleConnsPerHost = %d, and the default is %d; want 0 and 2", n, http.DefaultMaxIdleConnsPerHost)
	}
}

// 4-engineering/http-service/NOTES.md and EXPLAIN.md: when WriteTimeout runs out, the
// client gets no answer at all. After Shutdown with a context that has ended already,
// requests in progress are not waited for.
func TestWriteTimeoutAndShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{
		WriteTimeout: 50 * time.Millisecond,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(150 * time.Millisecond)
			w.WriteHeader(http.StatusGatewayTimeout)
		}),
	}
	go func() { _ = server.Serve(ln) }()
	defer func() { _ = server.Close() }()
	if resp, err := http.Get("http://" + ln.Addr().String()); err == nil {
		_ = resp.Body.Close()
		t.Errorf("the client got %s; want a connection without an answer", resp.Status)
	}
	go func() {
		if resp, err := http.Get("http://" + ln.Addr().String()); err == nil {
			_ = resp.Body.Close()
		}
	}()
	time.Sleep(50 * time.Millisecond)
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	start := time.Now()
	if err := server.Shutdown(ended); !errors.Is(err, context.Canceled) || time.Since(start) > 80*time.Millisecond {
		t.Errorf("Shutdown = %v after %v; want it to give up at once", err, time.Since(start))
	}
}
