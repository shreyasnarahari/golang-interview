// Package server gives a store an address. It is milestone 2 of the store.
//
// It speaks a part of RESP2, the protocol of Redis, so that redis-cli can use it. See
// the table of commands in SPEC.md.
//
//  1. Whatever bytes a client sends, it gets valid replies or a closed connection. No
//     input makes the server panic.
//  2. The memory that a connection takes is bounded by the Config, whatever its client
//     sends, announces, or does not read.
//  3. The replies to pipelined commands come in the order of the commands.
//  4. A command is executed if and only if it is answered, also during Shutdown. The one
//     exception is a client that is gone or does not read. And a reply never says that
//     something was done when the Backend returned an error.
//  5. Beyond MaxConns, a new client gets an error and is disconnected. The others notice
//     nothing.
//  6. An error from Accept does not end the server, as long as the listener is open.
package server

import (
	"context"
	"iter"
	"net"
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
type Server struct{}

// New returns a Server for b.
func New(b Backend, cfg Config) *Server {
	panic("TODO: implement New")
}

// Serve accepts clients on ln until Shutdown is called, and then returns nil. If ln is
// closed by somebody else, it returns that error. It is called once.
func (s *Server) Serve(ln net.Listener) error {
	panic("TODO: implement Serve")
}

// Shutdown ends the server in an orderly way. It closes the listener. Commands that a
// connection has received completely are executed and answered, and then the connection
// is closed. A client that has nothing to be answered does not delay it.
//
// Shutdown returns when all connections are closed. If ctx ends before, it closes the
// rest and returns the error of ctx.
func (s *Server) Shutdown(ctx context.Context) error {
	panic("TODO: implement Shutdown")
}
