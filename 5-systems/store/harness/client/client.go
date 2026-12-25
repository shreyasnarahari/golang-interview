// Package client is a small client for the store's server.
package client

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

// Conn is a connection. One goroutine may send while another receives.
type Conn struct {
	nc net.Conn
	r  *bufio.Reader
	w  *bufio.Writer
}

// Error is a reply that says that the command has failed. The connection still works.
type Error string

func (e Error) Error() string { return string(e) }

// ErrNil is the reply for a key that is not there.
var ErrNil = errors.New("client: no such key")

// Dial connects to a server.
func Dial(addr string) (*Conn, error) {
	nc, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return &Conn{nc, bufio.NewReader(nc), bufio.NewWriter(nc)}, nil
}

// Close closes the connection.
func (c *Conn) Close() error { return c.nc.Close() }

// Send adds a command to a pipeline. Flush sends it.
func (c *Conn) Send(args ...string) {
	_, _ = c.w.WriteString("*" + strconv.Itoa(len(args)) + "\r\n") // Flush reports errors
	for _, a := range args {
		_, _ = c.w.WriteString("$" + strconv.Itoa(len(a)) + "\r\n")
		_, _ = c.w.WriteString(a)
		_, _ = c.w.WriteString("\r\n")
	}
}

// Flush sends what Send has collected.
func (c *Conn) Flush() error { return c.w.Flush() }

// Receive returns the next reply, if it is a single value. The error is an Error or ErrNil if
// the server has answered, and another one if the connection is broken.
func (c *Conn) Receive() (string, error) {
	line, err := c.r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 3 || line[len(line)-2] != '\r' {
		return "", fmt.Errorf("client: invalid reply %q", line)
	}
	kind, text := line[0], line[1:len(line)-2]
	switch kind {
	case '+', ':':
		return text, nil
	case '-':
		return "", Error(text)
	case '$':
		n, err := strconv.Atoi(text)
		if n == -1 && err == nil {
			return "", ErrNil
		}
		if err != nil || n < 0 {
			break
		}
		b := make([]byte, n+2)
		if _, err := io.ReadFull(c.r, b); err != nil {
			return "", err
		}
		return string(b[:n]), nil
	}
	return "", fmt.Errorf("client: invalid reply %q", line)
}

// Do sends one command and waits for its reply.
func (c *Conn) Do(args ...string) (string, error) {
	c.Send(args...)
	if err := c.Flush(); err != nil {
		return "", err
	}
	return c.Receive()
}
