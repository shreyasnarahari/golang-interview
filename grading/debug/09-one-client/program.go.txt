// Package lineserver answers simple commands, one per line:
//
//	SET key value    ->  OK
//	GET key          ->  the value, or an empty line
//	anything else    ->  ERR and a message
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
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(conn, "%s\n", s.execute(line)); err != nil {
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
