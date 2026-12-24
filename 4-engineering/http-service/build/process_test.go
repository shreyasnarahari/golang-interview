package quotes

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang-interview/4-engineering/http-service/build/upstream"
)

// process is the service as a program of its own.
type process struct {
	public, admin string
	cmd           *exec.Cmd
	stdout        *bufio.Reader
	stderr        *lockedBuffer
}

func start(t *testing.T, args ...string) *process {
	t.Helper()
	up := httptest.NewServer(upstream.New())
	t.Cleanup(up.Close)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := &process{stderr: new(lockedBuffer)}
	p.cmd = exec.Command(self, append([]string{
		"-public=127.0.0.1:0", "-admin=127.0.0.1:0", "-upstream=" + up.URL,
		"-request-timeout=600ms", "-attempt-timeout=250ms", "-max-in-flight=20",
		"-read-header-timeout=300ms", "-ready-delay=200ms", "-drain-timeout=3s",
	}, args...)...)
	p.cmd.Env = append(os.Environ(), "QUOTES_CHILD=1")
	p.cmd.Stderr = p.stderr
	if _, err := p.cmd.StdinPipe(); err != nil { // stays open as long as this process lives
		t.Fatal(err)
	}
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
		if t.Failed() {
			t.Logf("log of the process:\n%s", lastBytes(p.stderr.String(), 2000))
		}
	})
	p.stdout = bufio.NewReader(out)
	line, err := p.stdout.ReadString('\n')
	if err != nil {
		t.Fatalf("the process did not start: %v\n%s", err, p.stderr.String())
	}
	if _, err := fmt.Sscanf(line, "public %s admin %s", &p.public, &p.admin); err != nil {
		t.Fatalf("unexpected output %q", line)
	}
	p.public, p.admin = "http://"+p.public, "http://"+p.admin
	return p
}

func lastBytes(s string, n int) string { return s[max(0, len(s)-n):] }

// stop sends SIGTERM and waits for the end. It returns what the process printed.
func (p *process) stop(t *testing.T) string {
	t.Helper()
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	rest := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(p.stdout)
		rest <- string(b)
	}()
	select {
	case out := <-rest:
		if err := p.cmd.Wait(); err != nil {
			t.Errorf("the process ended with %v; want exit code 0", err)
		}
		return out
	case <-time.After(6 * time.Second):
		t.Fatal("the process did not end after SIGTERM")
		return ""
	}
}

func TestSlowHeadersAreCutOff(t *testing.T) {
	t.Parallel()
	p := start(t)
	addr := strings.TrimPrefix(p.public, "http://")
	start := time.Now()
	var slow sync.WaitGroup
	for range 30 {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		slow.Go(func() {
			defer func() { _ = conn.Close() }()
			_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
			_, _ = io.WriteString(conn, "GET /quote/ABC HTTP/1.1\r\nHost: x\r\n") // and never the end
			_, err := io.Copy(io.Discard, conn)
			if d := time.Since(start); err != nil || d > 2500*time.Millisecond {
				t.Errorf("a client without the end of its headers was still connected after %v (%v); the limit is 300ms", d, err)
			}
		})
	}
	for range 5 {
		if got := get(t, p.public+"/quote/ABC"); got.status != 200 || got.took > time.Second {
			t.Errorf("a normal client got %d after %v", got.status, got.took)
		}
	}
	slow.Wait()
	// Too many bytes of headers are refused as well.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	go func() { fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: x\r\nX: %s\r\n\r\n", strings.Repeat("x", 200<<10)) }()
	if line, _ := bufio.NewReader(conn).ReadString('\n'); !strings.Contains(line, "431") {
		t.Errorf("200 KiB of headers: %q; want 431", line)
	}
}

func TestHangingUpstreamLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	p := start(t)
	get(t, p.public+"/quote/ABC")
	before := metric(t, p.admin, "quotes_goroutines")
	var wg sync.WaitGroup
	for range 15 {
		wg.Go(func() {
			if got := get(t, p.public+"/quote/HANG"); got.status != 504 || got.took > 1500*time.Millisecond {
				t.Errorf("status %d after %v; want 504 after about 600ms", got.status, got.took)
			}
		})
	}
	wg.Wait()
	after := before + 100
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline) && after > before+5; time.Sleep(20 * time.Millisecond) {
		http.DefaultClient.CloseIdleConnections()
		after = metric(t, p.admin, "quotes_goroutines")
	}
	if after > before+5 {
		t.Errorf("%v goroutines before the outage, and %v after it", before, after)
	}
}

func TestOverloadIsBounded(t *testing.T) {
	t.Parallel()
	p := start(t)
	var ok, refused atomic.Int32
	var clients sync.WaitGroup
	end := time.Now().Add(700 * time.Millisecond)
	for c := range 200 { // ten times the limit
		clients.Go(func() {
			for i := 0; time.Now().Before(end); i++ {
				got := get(t, fmt.Sprintf("%s/quote/S%c%c%c", p.public, 'A'+c/26, 'A'+c%26, 'A'+i%26))
				switch {
				case got.status == 200 && got.took < 3*time.Second:
					ok.Add(1)
				case got.status == 503:
					refused.Add(1)
					time.Sleep(20 * time.Millisecond)
				default:
					t.Errorf("status %d after %v", got.status, got.took)
				}
			}
		})
	}
	time.Sleep(300 * time.Millisecond)
	inFlight, goroutines := metric(t, p.admin, "quotes_in_flight"), metric(t, p.admin, "quotes_goroutines")
	clients.Wait()
	if inFlight > 20 || goroutines > 1200 {
		t.Errorf("%v requests in flight and %v goroutines with 200 clients; the limit is 20 requests", inFlight, goroutines)
	}
	if ok.Load() < 20 || refused.Load() < 20 {
		t.Errorf("%d answers and %d refusals; want many of both", ok.Load(), refused.Load())
	}
}

func TestShutdownFinishesWhatHasBegun(t *testing.T) {
	t.Parallel()
	p := start(t, "-ready-delay=500ms", "-request-timeout=3s", "-attempt-timeout=3s", "-drain-timeout=5s")
	var answered atomic.Int32
	request := func(symbol string) {
		if got := get(t, p.public+"/quote/"+symbol); got.status != 200 {
			t.Errorf("%s got %d; want 200", symbol, got.status)
		} else {
			answered.Add(1)
		}
	}
	// These take a second. They are in progress when the signal comes, and still when
	// the listener is closed.
	var long sync.WaitGroup
	const n = 8
	for c := range n {
		long.Go(func() { request("T" + string(rune('A'+c))) })
	}
	for metric(t, p.admin, "quotes_in_flight") < n {
		time.Sleep(time.Millisecond)
		if t.Failed() {
			return
		}
	}
	done := make(chan string, 1)
	go func() { done <- p.stop(t) }()

	// During the ready delay, the service says that it is leaving and still works.
	notReady := false
	for deadline := time.Now().Add(400 * time.Millisecond); time.Now().Before(deadline) && !notReady; time.Sleep(time.Millisecond) {
		notReady = get(t, p.admin+"/readyz").status == 503
	}
	if !notReady {
		t.Error("/readyz did not fail after SIGTERM")
	} else {
		request("ABC")
	}
	if got := get(t, p.admin+"/healthz"); got.status != 200 {
		t.Errorf("/healthz = %d during the shutdown; want 200", got.status)
	}
	long.Wait()
	out := <-done
	if want := fmt.Sprintf("audit closed with %d records\n", answered.Load()); out != want {
		t.Errorf("the process printed %q; want %q", out, want)
	}
	if _, err := net.DialTimeout("tcp", strings.TrimPrefix(p.public, "http://"), time.Second); err == nil {
		t.Error("the port is still open")
	}
}
