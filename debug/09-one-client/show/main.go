// Command show connects one client that sends 200 MiB and no newline.
package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"time"

	lineserver "golang-interview/debug/09-one-client"
)

func main() {
	client, conn := net.Pipe()
	go func() { _ = lineserver.New().ServeConn(conn) }()
	go func() { _, _ = io.Copy(os.Stdout, client) }() // prints what the server says
	chunk := make([]byte, 1<<20)
	for i := range 200 {
		_ = client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err := client.Write(chunk); err != nil {
			fmt.Printf("the server hung up after %d MiB: %v\n", i, err)
			break
		}
	}
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	fmt.Printf("%d MiB of heap in use, for one client that has not sent a command yet\n", m.HeapAlloc>>20)
	runtime.KeepAlive(client)
}
