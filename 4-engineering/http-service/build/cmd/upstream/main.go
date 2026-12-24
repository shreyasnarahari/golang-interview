// Command upstream runs the unreliable price service.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"golang-interview/4-engineering/http-service/build/upstream"
)

func main() {
	const addr = "localhost:9090"
	fmt.Println("listening on", addr)
	server := &http.Server{Addr: addr, Handler: upstream.New(), ReadHeaderTimeout: time.Second}
	fmt.Fprintln(os.Stderr, server.ListenAndServe())
	os.Exit(1)
}
