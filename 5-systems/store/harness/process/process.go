// Package process runs the store's server as a process of its own, so that it can be killed.
//
// The process is the test binary itself, started a second time. So it has the same code as
// the tests, including the parts that the grader has swapped in.
package process

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"golang-interview/5-systems/store/daemon"
)

const variable = "STORED_CHILD"

// Main belongs into the TestMain of a package that uses Start.
func Main(m *testing.M) {
	if os.Getenv(variable) == "" {
		os.Exit(m.Run())
	}
	go func() { // our parent holds the other end, and must not leave us behind
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(3)
	}()
	os.Exit(daemon.Main(os.Args[1:], os.Stdout, os.Stderr))
}

// Process is a server that runs.
type Process struct {
	Addr string // for clients
	cmd  *exec.Cmd
	log  *buffer
	ends func() error // waits, once
}

// Start starts a server with the arguments of cmd/stored, except for -addr. It returns when
// the server is ready. The test kills it at its end.
func Start(t testing.TB, args ...string) *Process {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := &Process{log: new(buffer)}
	p.cmd = exec.Command(self, append([]string{"-addr=127.0.0.1:0"}, args...)...)
	p.cmd.Env = append(os.Environ(), variable+"=1")
	p.cmd.Stderr = p.log
	p.ends = sync.OnceValue(p.cmd.Wait)
	if _, err := p.cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Kill)
	line, err := bufio.NewReader(out).ReadString('\n')
	addr, ok := strings.CutPrefix(strings.TrimSpace(line), "listening on ")
	if !ok {
		p.Kill()
		t.Fatalf("the server did not start: %q, %v\n%s", line, err, p.Log())
	}
	p.Addr = addr
	return p
}

// Kill ends the process at once, as kill -9 does, and waits until it is gone.
func (p *Process) Kill() {
	_ = p.cmd.Process.Kill()
	_ = p.ends()
}

// Signal sends a signal, and Wait waits for the end that follows.
func (p *Process) Signal(s os.Signal) error { return p.cmd.Process.Signal(s) }

// Wait waits for the end of the process. It returns an error unless the exit code is 0.
func (p *Process) Wait() error {
	if err := p.ends(); err != nil {
		return fmt.Errorf("%w\n%s", err, p.Log())
	}
	return nil
}

// Log returns what the process has written to its standard error.
func (p *Process) Log() string { return p.log.String() }

type buffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}
