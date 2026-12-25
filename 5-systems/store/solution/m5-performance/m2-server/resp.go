package server

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// protocolError is a violation after which the next command cannot be found any more. The
// client is told, and the connection is closed.
type protocolError string

func (e protocolError) Error() string { return "Protocol error: " + string(e) }

// maxLine limits a line of the protocol, and so an inline command.
const maxLine = 16 << 10

// minArg is what an argument costs at least, for its header in our memory.
const minArg = 16

// readCommand reads the next command. An empty one has no arguments. limit bounds the
// memory that it takes, and nothing is allocated because a client announces it.
func readCommand(r *bufio.Reader, limit int) ([]string, error) {
	line, err := readLine(r)
	if err != nil {
		return nil, err
	}
	if len(line) == 0 || line[0] != '*' {
		return strings.Fields(string(line)), nil // an inline command, as typed by hand
	}
	n, err := readNumber(line[1:])
	if err != nil || n > limit/minArg {
		return nil, protocolError("invalid multibulk length")
	}
	var args []string
	left := limit
	for range n {
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		if len(line) == 0 || line[0] != '$' {
			return nil, protocolError(fmt.Sprintf("expected '$', got %q", firstByte(line)))
		}
		size, err := readNumber(line[1:])
		if left -= minArg; err != nil || size < 0 || size > left {
			return nil, protocolError("invalid bulk length")
		}
		left -= size
		arg, err := readBulk(r, size)
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

func firstByte(line []byte) string { return string(line[:min(1, len(line))]) }

// readLine returns the next line without its end. It is valid until the next read.
func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadSlice('\n') // never grows its buffer
	if errors.Is(err, bufio.ErrBufferFull) {
		return nil, protocolError("too big inline request")
	}
	if err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(line[:len(line)-1], []byte("\r")), nil
}

// readNumber parses a length. Atoi alone would accept a plus sign.
func readNumber(b []byte) (int, error) {
	if len(b) == 0 || b[0] == '+' {
		return 0, strconv.ErrSyntax
	}
	return strconv.Atoi(string(b))
}

// readBulk reads size bytes and the end of the line. The buffer grows with what arrives.
func readBulk(r *bufio.Reader, size int) (string, error) {
	var b strings.Builder
	if size <= r.Size() {
		b.Grow(size)
	}
	if _, err := io.CopyN(&b, r, int64(size)); err != nil {
		return "", err
	}
	var end [2]byte
	if _, err := io.ReadFull(r, end[:]); err != nil {
		return "", err
	}
	if end != [2]byte{'\r', '\n'} {
		return "", protocolError("expected the end of a bulk string")
	}
	return b.String(), nil
}

// reply writes RESP2. A bufio.Writer keeps the first error, so nobody checks in between.
type reply struct{ *bufio.Writer }

func (w reply) line(kind byte, s string) {
	_ = w.WriteByte(kind)
	_, _ = w.WriteString(s)
	_, _ = w.WriteString("\r\n")
}

func (w reply) simple(s string) { w.line('+', s) }
func (w reply) int(n int64)     { w.line(':', strconv.FormatInt(n, 10)) }
func (w reply) array(n int)     { w.line('*', strconv.Itoa(n)) }
func (w reply) null()           { w.line('$', "-1") }

func (w reply) bulk(s string) {
	w.line('$', strconv.Itoa(len(s)))
	_, _ = w.WriteString(s)
	_, _ = w.WriteString("\r\n")
}

// oneLine keeps text from a client from ending the line of an error.
var oneLine = strings.NewReplacer("\r", " ", "\n", " ")

func (w reply) error(format string, args ...any) {
	w.line('-', "ERR "+oneLine.Replace(fmt.Sprintf(format, args...)))
}
