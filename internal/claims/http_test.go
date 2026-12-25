package claims

import (
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang-interview/4-engineering/http-service/drill/fakedb"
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

// 4-engineering/http-service/NOTES.md: the table with the defaults of both versions.
func TestJSONv2IsStricter(t *testing.T) {
	type value struct {
		Name string         `json:"name"`
		List []int          `json:"list"`
		Map  map[string]int `json:"map"`
		N    int            `json:"n,omitempty"`
		S    string         `json:"s,omitempty"`
	}
	for in, want := range map[string]struct {
		v1, v2   string // the name afterwards
		rejected bool   // by v2
	}{
		`{"NAME":"x"}`:            {"x", "", false},
		`{"name":"x","name":"y"}`: {"y", "x", true},
		"{\"name\":\"\xff\"}":     {"\ufffd", "", true},
		`{"unknown":1}`:           {"", "", false},
	} {
		var a, b value
		if err := json.Unmarshal([]byte(in), &a); err != nil || a.Name != want.v1 {
			t.Errorf("v1 makes %q of %s (%v); want %q", a.Name, in, err, want.v1)
		}
		if err := jsonv2.Unmarshal([]byte(in), &b); (err != nil) != want.rejected || b.Name != want.v2 {
			t.Errorf("v2 makes %q of %s (%v); want %q, and an error: %t", b.Name, in, err, want.v2, want.rejected)
		}
	}
	a, err1 := json.Marshal(value{})
	b, err2 := jsonv2.Marshal(value{})
	if string(a) != `{"name":"","list":null,"map":null}` || string(b) != `{"name":"","list":[],"map":{},"n":0}` {
		t.Errorf("the zero value is %s (%v) and %s (%v)", a, err1, b, err2)
	}
	if _, err := json.Marshal(time.Second); err != nil {
		t.Errorf("v1 cannot marshal a Duration: %v", err)
	}
	if _, err := jsonv2.Marshal(time.Second); err == nil {
		t.Error("v2 marshals a Duration without a format")
	}
	m := make(map[int]int)
	for i := range 100 {
		m[i] = i
	}
	x, _ := jsonv2.Marshal(m)
	y, _ := jsonv2.Marshal(m)
	if z, _ := jsonv2.Marshal(m); string(x) == string(y) && string(y) == string(z) {
		t.Error("v2 has written 100 keys in the same order three times")
	}
	x, _ = jsonv2.Marshal(m, jsonv2.Deterministic(true))
	if y, _ = jsonv2.Marshal(m, jsonv2.Deterministic(true)); string(x) != string(y) {
		t.Error("with Deterministic, the order changes")
	}
	var v value
	if err := jsonv2.UnmarshalRead(strings.NewReader(`{"name":"x"} garbage`), &v); err == nil {
		t.Error("UnmarshalRead of v2 accepts what comes after the value")
	}
	if err := jsonv2.Unmarshal([]byte(`{"unknown":1}`), &v, jsonv2.RejectUnknownMembers(true)); err == nil {
		t.Error("RejectUnknownMembers accepts an unknown member")
	}
}

// 4-engineering/http-service/NOTES.md: whoever needs a connection waits as long as the context
// allows, and Stats counts it.
func TestThePoolIsAQueue(t *testing.T) {
	db, _ := fakedb.Open() // one connection
	defer func() { _ = db.Close() }()
	busy, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := db.Conn(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a second connection: %v; want the error of the context", err)
	}
	if s := db.Stats(); s.WaitCount != 1 || s.WaitDuration < 20*time.Millisecond {
		t.Errorf("Stats: %d waited for %v; want 1, for 20ms or more", s.WaitCount, s.WaitDuration)
	}
	_ = busy.Close()
}
