// Command run executes one of the litmus programs.
//
//	go run -race ./2-concurrency/memory-model/drill/run 3
package main

import (
	"fmt"
	"os"
	"strconv"

	litmus "golang-interview/2-concurrency/memory-model/drill"
)

func main() {
	if len(os.Args) == 2 {
		if n, err := strconv.Atoi(os.Args[1]); err == nil && n >= 1 && n <= len(litmus.Programs) {
			litmus.Programs[n-1]()
			return
		}
	}
	fmt.Fprintf(os.Stderr, "usage: run <1 to %d>\n", len(litmus.Programs))
	os.Exit(2)
}
