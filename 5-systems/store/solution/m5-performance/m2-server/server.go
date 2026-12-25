// Package server is the server of milestone 2 after milestone 5: the writes of a pipeline do
// not wait for each other.
//
// Every connection has one goroutine, which reads a command, executes it, and writes the
// reply into a buffer. The buffer is sent when it is full and before the connection waits
// for input. So a pipeline of a hundred commands does not cost a hundred packets, and
// nobody ever waits for a reply that lies in the buffer.
package server

import (
	"bufio"
	"context"
	"errors"
	"io"
	"iter"
	"net"
	"sync"
	"time"

	core "golang-interview/5-systems/store/m1-core"
)

// Backend is what the server needs from a store. An error means that the write did not
// happen, as far as the store knows.
type Backend interface {
	Get(key string) (core.Item, bool)
	Set(key string, it core.Item) error
	Delete(key string) (bool, error)
	CompareAndSwap(key, old, new string) (bool, error)
	Range(from, to string) iter.Seq2[string, core.Item]
	Len() int
}

// setLater is what a Backend can have in addition. SetLater starts a Set, and the function
// that it returns waits for the result. Writes that are started one after the other happen
// in that order.
type setLater interface {
	SetLater(key string, it core.Item) (wait func() error)
}

// maxUnsettled limits how many writes of one connection can be on their way. Together, they
// may have as many bytes as one command.
const maxUnsettled = 128

// Config has the limits of a server. All of them must be positive.
type Config struct {
	MaxConns     int           // clients at the same time
	MaxCommand   int           // bytes of one command, with everything that belongs to it
	IdleTimeout  time.Duration // for a client to send its next command completely
	WriteTimeout time.Duration // for a client to take what is written to it
}

// DefaultConfig returns limits that suit a small machine.
func DefaultConfig() Config {
	return Config{MaxConns: 1000, MaxCommand: 1 << 20, IdleTimeout: 5 * time.Minute, WriteTimeout: 10 * time.Second}
}

// Server serves one Backend.
type Server struct {
	backend Backend
	cfg     Config

	mu       sync.Mutex
	listener net.Listener
	conns    map[*conn]bool
	stopping bool

	done sync.WaitGroup // one for every connection
	quit chan struct{}  // closed when stopping is set
}

// New returns a Server for b.
func New(b Backend, cfg Config) *Server {
	return &Server{backend: b, cfg: cfg, conns: make(map[*conn]bool), quit: make(chan struct{})}
}

// Serve accepts clients on ln until Shutdown is called, and then returns nil. If ln is
// closed by somebody else, it returns that error. It is called once.
func (s *Server) Serve(ln net.Listener) error {
	s.mu.Lock()
	s.listener = ln
	if s.stopping {
		s.mu.Unlock()
		return ln.Close()
	}
	s.mu.Unlock()

	const shortest, longest = 5 * time.Millisecond, time.Second
	pause := shortest
	for {
		nc, err := ln.Accept()
		if err == nil {
			pause = shortest
			s.admit(nc)
			continue
		}
		select {
		case <-s.quit:
			return nil
		default:
		}
		if errors.Is(err, net.ErrClosed) {
			return err
		}
		// Usually the process has no file descriptor left. That passes when clients go.
		select {
		case <-s.quit:
			return nil
		case <-time.After(pause):
			pause = min(2*pause, longest)
		}
	}
}

// admit starts to serve a client, or turns it away.
func (s *Server) admit(nc net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopping {
		_ = nc.Close()
		return
	}
	if len(s.conns) >= s.cfg.MaxConns {
		// The buffer of a new socket has room for one line, so this does not block for
		// long. The deadline is for the case that it does.
		_ = nc.SetWriteDeadline(time.Now().Add(10 * time.Millisecond))
		_, _ = io.WriteString(nc, "-ERR max number of clients reached\r\n")
		_ = nc.Close()
		return
	}
	c := newConn(s, nc)
	s.conns[c] = true
	s.done.Go(func() {
		defer func() {
			c.close()
			s.mu.Lock()
			delete(s.conns, c)
			s.mu.Unlock()
		}()
		c.serve()
	})
}

// Shutdown ends the server in an orderly way. It closes the listener. Commands that a
// connection has received completely are executed and answered, and then the connection
// is closed. A client that has nothing to be answered does not delay it.
//
// Shutdown returns when all connections are closed. If ctx ends before, it closes the
// rest and returns the error of ctx.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if !s.stopping {
		s.stopping = true
		close(s.quit)
		if s.listener != nil {
			_ = s.listener.Close()
		}
	}
	for c := range s.conns {
		c.stopReading()
	}
	s.mu.Unlock()

	drained := make(chan struct{})
	go func() {
		s.done.Wait()
		close(drained)
	}()
	select {
	case <-drained:
		return nil
	case <-ctx.Done():
	}
	s.mu.Lock()
	for c := range s.conns {
		_ = c.nc.Close()
	}
	s.mu.Unlock()
	<-drained
	return ctx.Err()
}

// conn is one client.
type conn struct {
	srv *Server
	nc  net.Conn
	r   *bufio.Reader
	w   reply

	// unsettled has the writes that were started and not answered. They are settled before
	// anything else is executed, written or waited for. So a client sees no difference: its
	// commands happen in order, and an answer means that the write is durable.
	unsettled      []func() error
	unsettledBytes int

	mu       sync.Mutex // guards the read deadline, which two goroutines set
	stopping bool
}

func newConn(s *Server, nc net.Conn) *conn {
	c := &conn{srv: s, nc: nc}
	c.r = bufio.NewReaderSize(flushingReader{c}, maxLine)
	c.w = reply{bufio.NewWriterSize(limitedWriter{nc, s.cfg.WriteTimeout}, 16<<10)}
	return c
}

// flushingReader sends all replies before it waits for the client.
type flushingReader struct{ c *conn }

func (r flushingReader) Read(b []byte) (int, error) {
	r.c.settle()
	if err := r.c.w.Flush(); err != nil {
		return 0, err
	}
	return r.c.nc.Read(b)
}

// limitedWriter gives every write to the network a deadline of its own.
type limitedWriter struct {
	nc    net.Conn
	limit time.Duration
}

func (w limitedWriter) Write(b []byte) (int, error) {
	if err := w.nc.SetWriteDeadline(time.Now().Add(w.limit)); err != nil {
		return 0, err
	}
	return w.nc.Write(b)
}

// stopReading makes the connection end as soon as it would have to wait for its client.
func (c *conn) stopReading() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopping = true
	_ = c.nc.SetReadDeadline(time.Unix(1, 0))
}

// allowReading gives the client time for its next command.
func (c *conn) allowReading() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.stopping {
		_ = c.nc.SetReadDeadline(time.Now().Add(c.srv.cfg.IdleTimeout))
	}
}

// settle waits for the writes that are on their way, and answers them.
func (c *conn) settle() {
	for i, wait := range c.unsettled {
		c.unsettled[i] = nil
		if err := wait(); err != nil {
			c.w.error("%v", err)
		} else {
			c.w.simple("OK")
		}
	}
	c.unsettled, c.unsettledBytes = c.unsettled[:0], 0
}

func (c *conn) serve() {
	for {
		c.allowReading()
		args, err := readCommand(c.r, c.srv.cfg.MaxCommand)
		if err != nil {
			c.settle()
		}
		if bad, ok := errors.AsType[protocolError](err); ok {
			c.w.error("%s", bad)
		}
		if err != nil { // the end of the input, a deadline, or nonsense
			break
		}
		if len(args) > 0 && !c.execute(args) {
			break
		}
	}
	_ = c.w.Flush()
}

// silence is after how long we believe that a client has nothing on its way to us.
const silence = 250 * time.Millisecond

// close ends the connection without losing replies. What we have written may still be in the
// kernel, because the client reads slowly. If the kernel gets input for a socket that is
// closed, it sends a reset, and throws those replies away. So say that nothing more will come,
// and drop the input until the client closes its side. One that is silent cannot cause a
// reset, so nobody has to wait for it. One that is still sending gets as much time as for
// taking a reply.
func (c *conn) close() {
	if half, ok := c.nc.(interface{ CloseWrite() error }); ok && half.CloseWrite() == nil {
		_ = c.nc.SetReadDeadline(time.Now().Add(silence))
		if n, err := c.nc.Read(make([]byte, 4<<10)); n > 0 && err == nil {
			_ = c.nc.SetReadDeadline(time.Now().Add(c.srv.cfg.WriteTimeout))
			_, _ = io.Copy(io.Discard, c.nc)
		}
	}
	_ = c.nc.Close()
}
