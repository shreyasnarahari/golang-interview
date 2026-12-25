package server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	core "golang-interview/5-systems/store/m1-core"
)

// backend is a store in memory that can fail and be slow.
type backend struct {
	*core.Store
	writes atomic.Int64
	broken atomic.Bool
	delay  time.Duration
}

var errBroken = errors.New("disk on fire\r\n+OK")

func (b *backend) write() error {
	time.Sleep(b.delay)
	if b.broken.Load() {
		return errBroken
	}
	b.writes.Add(1)
	return nil
}

func (b *backend) Set(key string, it core.Item) error {
	err := b.write()
	if err == nil {
		b.Store.Set(key, it)
	}
	return err
}

func (b *backend) Delete(key string) (bool, error) {
	if err := b.write(); err != nil {
		return false, err
	}
	return b.Store.Delete(key), nil
}

func (b *backend) CompareAndSwap(key, old, new string) (bool, error) {
	if err := b.write(); err != nil {
		return false, err
	}
	return b.Store.CompareAndSwap(key, old, new), nil
}

func (b *backend) Range(from, to string) iter.Seq2[string, core.Item] { return b.Store.Range(from, to) }

func testConfig() Config {
	return Config{MaxConns: 100, MaxCommand: 1 << 20, IdleTimeout: 20 * time.Second, WriteTimeout: 20 * time.Second}
}

type fixture struct {
	*Server
	backend *backend
	addr    string
	served  chan error
}

func start(t testing.TB, cfg Config) *fixture {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return startOn(t, cfg, ln, 0)
}

func startOn(t testing.TB, cfg Config, ln net.Listener, delay time.Duration) *fixture {
	t.Helper()
	b := &backend{Store: core.New(), delay: delay}
	f := &fixture{Server: New(b, cfg), backend: b, addr: ln.Addr().String(), served: make(chan error, 1)}
	go func() { f.served <- f.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = f.Shutdown(ctx)
		b.Close()
	})
	return f
}

type client struct {
	t testing.TB
	net.Conn
	r *bufio.Reader
}

func (f *fixture) dial(t testing.TB) *client {
	t.Helper()
	nc, err := net.Dial("tcp", f.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nc.Close() })
	_ = nc.SetDeadline(time.Now().Add(15 * time.Second))
	return &client{t, nc, bufio.NewReader(nc)}
}

func encode(args ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	return b.String()
}

func (c *client) send(raw string) {
	c.t.Helper()
	if _, err := io.WriteString(c, raw); err != nil {
		c.t.Fatalf("sending: %v", err)
	}
}

// readReply returns a reply in a short form: +OK, -ERR ..., :1, "bulk", nil, [a b].
func readReply(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	body, ok := strings.CutSuffix(line, "\r\n")
	if !ok || body == "" || strings.ContainsRune(body, '\r') {
		return "", fmt.Errorf("invalid line %q", line)
	}
	switch body[0] {
	case '+', '-':
		return body, nil
	case ':':
		if _, err := strconv.ParseInt(body[1:], 10, 64); err != nil {
			return "", fmt.Errorf("invalid integer %q", line)
		}
		return body, nil
	}
	n, err := strconv.Atoi(body[1:])
	if err != nil || n < -1 {
		return "", fmt.Errorf("invalid length %q", line)
	}
	switch {
	case body[0] == '$' && n < 0:
		return "nil", nil
	case body[0] == '$':
		b := make([]byte, n+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		if string(b[n:]) != "\r\n" {
			return "", fmt.Errorf("a bulk string ends with %q", b[n:])
		}
		return strconv.Quote(string(b[:n])), nil
	case body[0] == '*' && n >= 0:
		items := make([]string, n)
		for i := range items {
			if items[i], err = readReply(r); err != nil {
				return "", err
			}
		}
		return fmt.Sprint(items), nil
	}
	return "", fmt.Errorf("invalid reply %q", line)
}

func (c *client) want(want string) {
	c.t.Helper()
	got, err := readReply(c.r)
	if err != nil {
		c.t.Fatalf("no reply, but %v; want %s", err, want)
	}
	if prefix, ok := strings.CutSuffix(want, "..."); got != want && (!ok || !strings.HasPrefix(got, prefix)) {
		c.t.Fatalf("the reply is %s; want %s", got, want)
	}
}

// wantEnd checks that the server closes the connection without another reply.
func (c *client) wantEnd() {
	c.t.Helper()
	if got, err := readReply(c.r); err == nil {
		c.t.Fatalf("the reply is %s; want the end of the connection", got)
	} else if errors.Is(err, os.ErrDeadlineExceeded) {
		c.t.Fatal("the connection is still open")
	}
}

func TestCommands(t *testing.T) {
	c := start(t, testConfig()).dial(t)
	for _, tt := range []struct{ command, want string }{
		{"PING", "+PONG"},
		{"ping", "+PONG"},
		{"PING|a b", `"a b"`},
		{"ECHO|", `""`},
		{"GET|k", "nil"},
		{"SET|k|v\r\nw\x00", "+OK"},
		{"GET|k", `"v\r\nw\x00"`},
		{"PTTL|k", ":-1"},
		{"PTTL|x", ":-2"},
		{"CAS|k|x|y", ":0"},
		{"CAS|k|v\r\nw\x00|2", ":1"},
		{"CAS|new|x|y", ":0"},
		{"SET||empty key", "+OK"},
		{"GET|", `"empty key"`},
		{"DBSIZE", ":2"},
		{"DEL|k|x|k|", ":2"},
		{"SET|a|1", "+OK"},
		{"SET|b|2", "+OK"},
		{"SET|c|3", "+OK"},
		{"RANGE|a|c|10", `["a" "1" "b" "2"]`},
		{"RANGE|b||10", `["b" "2" "c" "3"]`},
		{"RANGE|||1", `["a" "1"]`},
		{"RANGE|||0", `[]`},
		{"SET|t|v|px|60000", "+OK"},
		{"SET|t|v|EX|0", "-ERR invalid expire time..."},
		{"SET|t|v|EX|9223372036854775807", "-ERR invalid expire time..."},
		{"SET|t|v|EX", "-ERR..."},
		{"SET|t|v|XX|1", "-ERR..."},
		{"GET", "-ERR wrong number of arguments for 'get' command"},
		{"GET|a|b", "-ERR wrong number of arguments for 'get' command"},
		{"RANGE|||-1", "-ERR..."},
		{"NO\r\n+SUCH|a", "-ERR unknown command..."},
		{"SET|short|v|PX|1", "+OK"},
	} {
		c.send(encode(strings.Split(tt.command, "|")...))
		c.want(tt.want)
	}
	time.Sleep(5 * time.Millisecond)
	c.send(encode("GET", "short"))
	c.want("nil")

	c.send("\r\nset  k\tinline\r\nGET k\n")
	c.want("+OK")
	c.want(`"inline"`)
	c.send(encode("QUIT") + encode("PING"))
	c.want("+OK")
	c.wantEnd()
}

// Invariant 3. Half a command at the end must not hold back the replies before it.
func TestPipelining(t *testing.T) {
	c := start(t, testConfig()).dial(t)
	const n = 5000
	go func() {
		var b strings.Builder
		for i := range n {
			b.WriteString(encode("SET", "k", strconv.Itoa(i)) + encode("GET", "k"))
		}
		_, _ = io.WriteString(c, b.String())
	}()
	for i := range n {
		c.want("+OK")
		c.want(strconv.Quote(strconv.Itoa(i)))
	}
	rest := encode("ECHO", "x")
	for i := range len(rest) {
		c.send(encode("PING") + rest[:i])
		c.want("+PONG")
		c.send(rest[i:])
		c.want(`"x"`)
	}
}

// Invariant 1. After a violation there is an error, and then the end.
func TestNonsense(t *testing.T) {
	cfg := testConfig()
	cfg.MaxCommand = 100_000
	f := start(t, cfg)
	for _, raw := range []string{
		"*x\r\n", "*\r\n", "*+1\r\n$4\r\nPING\r\n",
		"*1\r\nPING\r\n", "*1\r\n\r\n", "*1\r\n$x\r\n", "*1\r\n$-1\r\n", "*2\r\n$4\r\nPING\r\n:1\r\n",
		"*1\r\n$4\r\nPINGxx", "*1\r\n$3\r\nPING\r\n",
		"*9999999999999999999999\r\n", "*2147483647\r\n", "*1\r\n$2147483647\r\n", "*1\r\n$100001\r\n",
		"*3\r\n$3\r\nSET\r\n$60000\r\n" + strings.Repeat("k", 60000) + "\r\n$60000\r\n", // too much together
		strings.Repeat("x", 1<<20),
	} {
		c := f.dial(t)
		c.send(encode("PING"))
		_, _ = io.WriteString(c, raw+encode("PING")) // the end can come while this is sent
		c.want("+PONG")
		c.want("-ERR Protocol error...")
		c.wantEnd()
	}
	for _, raw := range []string{"*0\r\n", "*-1\r\n", "\r\n", "  \n"} { // nothing to do, and not wrong
		c := f.dial(t)
		c.send(raw + encode("PING"))
		c.want("+PONG")
	}
	for _, raw := range []string{"*1\r\n", "*1\r\n$4\r\nPI", "PING"} { // the client goes in the middle
		c := f.dial(t)
		c.send(raw)
		_ = c.Conn.(*net.TCPConn).CloseWrite()
		c.wantEnd()
	}
}

func heapInUse() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc)
}

// Invariant 2: clients that announce much and send little.
func TestAnnouncedMemoryIsNotAllocated(t *testing.T) {
	cfg := testConfig()
	cfg.MaxCommand = 64 << 20
	f := start(t, cfg)
	before := heapInUse()
	for i := range 40 {
		c := f.dial(t)
		c.send(encode("PING") + []string{"*4000000\r\n", "*2\r\n$3\r\nGET\r\n$60000000\r\nabc"}[i%2])
		c.want("+PONG")
	}
	time.Sleep(50 * time.Millisecond)
	if grown := heapInUse() - before; grown > 20<<20 {
		t.Errorf("40 clients that sent some bytes take %d MiB", grown>>20)
	}
}

// Invariant 2 and WriteTimeout: a client that asks and does not read.
func TestClientThatDoesNotRead(t *testing.T) {
	cfg := testConfig()
	cfg.WriteTimeout = 300 * time.Millisecond
	f := start(t, cfg)
	c := f.dial(t)
	c.send(encode("SET", "big", strings.Repeat("v", 500_000)))
	c.want("+OK")
	before := heapInUse()
	start := time.Now()
	ask := []byte(strings.Repeat(encode("GET", "big"), 10_000)) // 5 GB of replies
	for {
		if _, err := c.Write(ask); err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatal("a client that does not read is still connected")
			}
			break
		}
		if grown := heapInUse() - before; grown > 30<<20 {
			t.Fatalf("a client that does not read takes %d MiB", grown>>20)
		}
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("a client that does not read was cut off after %v; the limit is %v", took, cfg.WriteTimeout)
	}
	other := f.dial(t)
	other.send(encode("PING"))
	other.want("+PONG")
}

// IdleTimeout is for the whole command, so a byte now and then does not help.
func TestClientThatTakesItsTime(t *testing.T) {
	cfg := testConfig()
	cfg.IdleTimeout = 300 * time.Millisecond
	f := start(t, cfg)
	quiet, slow, busy := f.dial(t), f.dial(t), f.dial(t)
	begin := time.Now()
	go func() {
		for {
			if _, err := io.WriteString(slow, "x"); err != nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	for range 8 {
		time.Sleep(50 * time.Millisecond)
		busy.send(encode("PING"))
		busy.want("+PONG")
	}
	quiet.wantEnd()
	slow.wantEnd()
	if took := time.Since(begin); took > 3*time.Second {
		t.Errorf("cut off after %v; the limit is %v", took, cfg.IdleTimeout)
	}
}

// Invariant 4, second half.
func TestFailedWritesAreReported(t *testing.T) {
	f := start(t, testConfig())
	c := f.dial(t)
	c.send(encode("SET", "k", "old"))
	c.want("+OK")
	f.backend.broken.Store(true)
	for _, args := range [][]string{{"SET", "k", "new"}, {"DEL", "k"}, {"CAS", "k", "old", "new"}} {
		c.send(encode(args...))
		c.want("-ERR...")
	}
	c.send(encode("GET", "k")) // the error had a line break in it, and the next reply still fits
	c.want(`"old"`)
}

// Invariant 5.
func TestTooManyClients(t *testing.T) {
	cfg := testConfig()
	cfg.MaxConns = 3
	f := start(t, cfg)
	var in []*client
	for range 3 {
		c := f.dial(t)
		c.send(encode("PING"))
		c.want("+PONG")
		in = append(in, c)
	}
	for range 5 {
		c := f.dial(t)
		c.want("-ERR max number of clients reached")
		c.wantEnd()
	}
	for _, c := range in {
		c.send(encode("PING"))
		c.want("+PONG")
	}
	_ = in[0].Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		c := f.dial(t)
		_, _ = io.WriteString(c, encode("PING"))
		if got, _ := readReply(c.r); got == "+PONG" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the place of a client that has gone is not free")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// flaky is a listener whose Accept fails a few times.
type flaky struct {
	net.Listener
	calls, failures atomic.Int64
}

func (l *flaky) Accept() (net.Conn, error) {
	l.calls.Add(1)
	if l.failures.Add(-1) >= 0 {
		return nil, &net.OpError{Op: "accept", Net: "tcp", Err: os.NewSyscallError("accept", syscall.EMFILE)}
	}
	return l.Listener.Accept()
}

// Invariant 6. The errors pass only with time, so there is no use in trying all the time.
func TestAcceptErrors(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := &flaky{Listener: ln}
	l.failures.Store(4)
	f := startOn(t, testConfig(), l, 0)
	c := f.dial(t)
	c.send(encode("PING"))
	c.want("+PONG")

	l.failures.Store(1 << 40)
	f.dial(t)
	time.Sleep(300 * time.Millisecond)
	if n := l.calls.Load(); n > 300 {
		t.Errorf("Accept was called %d times in 300ms while it failed", n)
	}
	c.send(encode("PING"))
	c.want("+PONG")
	if err := f.Shutdown(t.Context()); err != nil {
		t.Error(err)
	}
	select {
	case err := <-f.served:
		if err != nil {
			t.Errorf("Serve = %v after Shutdown; want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("Serve did not return after Shutdown")
	}
}

// Invariant 4 under load. Every client sends without a pause and counts its replies. In
// the end there must be as many replies as writes.
func TestShutdownUnderLoad(t *testing.T) {
	for round := range 5 {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		f := startOn(t, testConfig(), ln, 50*time.Microsecond)
		const clients = 10
		var replies atomic.Int64
		var wg sync.WaitGroup
		for i := range clients {
			c := f.dial(t)
			c.send(encode("PING")) // whoever is not accepted yet when the listener closes gets a reset
			c.want("+PONG")
			wg.Go(func() { // sends more than anybody can execute
				batch := strings.Repeat(encode("SET", strconv.Itoa(i), "v"), 200)
				for {
					if _, err := io.WriteString(c, batch); err != nil {
						return
					}
				}
			})
			wg.Go(func() {
				defer func() { _ = c.Close() }()
				for {
					got, err := readReply(c.r)
					if errors.Is(err, io.EOF) {
						return
					}
					if err != nil || got != "+OK" {
						t.Errorf("round %d: got %q, %v; want +OK or the end", round, got, err)
						return
					}
					replies.Add(1)
				}
			})
		}
		idle := f.dial(t)
		time.Sleep(50 * time.Millisecond)
		begin := time.Now()
		if err := f.Shutdown(t.Context()); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
		if took := time.Since(begin); took > 3*time.Second {
			t.Errorf("Shutdown took %v", took)
		}
		wg.Wait()
		idle.wantEnd()
		if executed := f.backend.writes.Load(); replies.Load() != executed || executed == 0 {
			t.Errorf("round %d: %d writes were executed, and %d were answered", round, executed, replies.Load())
		}
		if _, err := net.Dial("tcp", f.addr); err == nil {
			t.Error("the listener is still open after Shutdown")
		}
	}
}

// A client reads a large reply slowly, and still sends commands. When the shutdown begins, a
// part of the reply is in the buffers of the kernel. If the connection is closed now, the next
// command that arrives makes the kernel throw that part away.
func TestShutdownWithASlowReader(t *testing.T) {
	f := start(t, testConfig())
	c := f.dial(t)
	big := strings.Repeat("v", 1_000_000)
	c.send(encode("SET", "big", big))
	c.want("+OK")
	c.send(strings.Repeat(encode("GET", "big"), 3))
	time.Sleep(50 * time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- f.Shutdown(context.Background()) }()
	got := 0
	buf := make([]byte, 16<<10)
	for {
		n, err := c.r.Read(buf)
		got += n
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("after %d bytes: %v", got, err)
		}
		time.Sleep(5 * time.Millisecond) // about 1 s for all
		_, _ = io.WriteString(c, encode("PING"))
	}
	if want := 3 * len("$1000000\r\n\r\n"+big); got < want {
		t.Errorf("the client got %d bytes; the three replies have %d", got, want)
	}
	_ = c.Close()
	if err := <-done; err != nil {
		t.Error(err)
	}
}

// Commands that have arrived together with the one in progress are not dropped.
func TestShutdownFinishesWhatHasArrived(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := startOn(t, testConfig(), ln, 20*time.Millisecond)
	c := f.dial(t)
	c.send(strings.Repeat(encode("SET", "k", "v"), 10))
	for f.backend.writes.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	if err := f.Shutdown(t.Context()); err != nil {
		t.Error(err)
	}
	for range 10 {
		c.want("+OK")
	}
	c.wantEnd()
}

func TestShutdownDoesNotWaitForEver(t *testing.T) {
	f := start(t, testConfig())
	c := f.dial(t)
	c.send(encode("SET", "big", strings.Repeat("v", 1_000_000)))
	c.want("+OK")
	c.send(strings.Repeat(encode("GET", "big"), 100)) // and does not read
	time.Sleep(50 * time.Millisecond)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	begin := time.Now()
	if err := f.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v; want the error of its context", err)
	}
	if took := time.Since(begin); took > 3*time.Second {
		t.Errorf("Shutdown took %v; its context ended after 200ms", took)
	}
}

// Invariant 1 for everything that nobody has thought of. Whatever comes in, what comes out
// is a sequence of valid replies.
func FuzzServer(f *testing.F) {
	for _, seed := range []string{
		encode("SET", "k", "v") + encode("GET", "k"), "PING\r\n", "*1\r\n$4\r\nPI", "*-1\r\n", "$5\r\nhello\r\n",
		encode("RANGE", "", "", "5") + encode("DEL", "k") + encode("QUIT"), "*3\r\n$3\r\nCAS\r\n$-1\r\n",
		encode("SET", "k", "v", "PX", "1"), "\x00\xff\r\n", "*2\r\n$4\r\nECHO\r\n$3\r\n\r\n\r\r\n",
	} {
		f.Add([]byte(seed))
	}
	cfg := testConfig()
	cfg.MaxCommand = 4096
	s := start(f, cfg)
	f.Fuzz(func(t *testing.T, input []byte) {
		c := s.dial(t)
		go func() {
			_, _ = c.Write(input)
			_ = c.Conn.(*net.TCPConn).CloseWrite()
		}()
		output, err := io.ReadAll(c)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatal("the connection is still open")
		}
		r := bufio.NewReader(bytes.NewReader(output))
		for {
			if _, err := readReply(r); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatalf("the output is not valid: %v\n%q", err, output)
			}
		}
	})
}

// The real client, if there is one. REDIS_CLI can hold a command with arguments.
func TestRedisCLI(t *testing.T) {
	cli := strings.Fields(os.Getenv("REDIS_CLI"))
	if len(cli) == 0 {
		cli = []string{"redis-cli"}
	}
	if _, err := exec.LookPath(cli[0]); err != nil {
		t.Skip("there is no redis-cli; REDIS_CLI can name one")
	}
	host, port, _ := net.SplitHostPort(start(t, testConfig()).addr)
	for _, tt := range []struct{ args, want string }{
		{"PING", "PONG"}, {"SET k v EX 100", "OK"}, {"GET k", "v"}, {"CAS k v w", "1"}, {"GET k", "w"},
		{"RANGE a z 10", "k\nw"}, {"DEL k", "1"}, {"DBSIZE", "0"},
	} {
		args := append(append(cli[1:len(cli):len(cli)], "-h", host, "-p", port), strings.Fields(tt.args)...)
		out, err := exec.Command(cli[0], args...).CombinedOutput()
		if got := strings.TrimSpace(string(out)); err != nil || got != tt.want {
			t.Errorf("redis-cli %s: %q, %v; want %q", tt.args, got, err, tt.want)
		}
	}
}
