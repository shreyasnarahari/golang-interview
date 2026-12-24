// Package lineserver is the repaired version.
package lineserver

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
)

// maxLine is the longest line, including its newline.
const maxLine = 64 << 10

// Server is a small key-value server.
type Server struct {
	mu     sync.Mutex
	values map[string]string
}

// New returns an empty server.
func New() *Server {
	return &Server{values: make(map[string]string)}
}

// ServeConn answers the commands of one client until it disconnects. It closes the
// connection.
func (s *Server) ServeConn(conn net.Conn) error {
	defer func() { _ = conn.Close() }()
	r := bufio.NewReaderSize(conn, maxLine)
	for {
		// ReadSlice never reads more than the buffer holds. The slice is valid until
		// the next read, and execute gets a copy.
		line, err := r.ReadSlice('\n')
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			_, _ = fmt.Fprintln(conn, "ERR line too long")
			return err
		case errors.Is(err, io.EOF):
			return nil
		case err != nil:
			return err
		}
		if _, err := fmt.Fprintf(conn, "%s\n", s.execute(string(line))); err != nil {
			return err
		}
	}
}

func (s *Server) execute(line string) string {
	fields := strings.Fields(line)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case len(fields) == 3 && fields[0] == "SET":
		s.values[fields[1]] = fields[2]
		return "OK"
	case len(fields) == 2 && fields[0] == "GET":
		return s.values[fields[1]]
	}
	return "ERR unknown command"
}
