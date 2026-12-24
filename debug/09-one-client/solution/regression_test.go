package lineserver

import (
	"bufio"
	"net"
	"testing"
	"time"
)

func TestAnEndlessLineIsRefused(t *testing.T) {
	client, conn := net.Pipe()
	go func() { _ = New().ServeConn(conn) }()
	_ = client.SetDeadline(time.Now().Add(5 * time.Second))
	go func() { _, _ = client.Write(make([]byte, 1<<20)) }()
	got, err := bufio.NewReader(client).ReadString('\n')
	if got != "ERR line too long\n" {
		t.Errorf("answer = %q, %v; want ERR line too long", got, err)
	}
}
