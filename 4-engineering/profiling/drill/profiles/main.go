// Command profiles writes the CPU profiles of an old and a new version of a program.
//
//	go run ./4-engineering/profiling/drill/profiles /tmp/profiles
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"time"
)

var sink uint64

// spin stands for real work.
//
//go:noinline
func spin(n int) {
	x := sink
	for range n * 1000 {
		x = x*31 + 7
	}
	sink = x
}

//go:noinline
func decode(n int) { spin(n); sink++ }

//go:noinline
func validate(n int) { spin(n); sink++ }

//go:noinline
func enrich(n int) { spin(n); sink++ }

//go:noinline
func encode(n int) { spin(n); sink++ }

// The new version takes about as long in total as the old one.
func oldVersion() { decode(40); validate(10); enrich(20); encode(40) }
func newVersion() { decode(40); validate(35); enrich(20); encode(15) }

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: profiles <directory>")
		os.Exit(2)
	}
	for name, version := range map[string]func(){"old": oldVersion, "new": newVersion} {
		if err := record(filepath.Join(os.Args[1], name+".pprof"), version); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func record(path string, version func()) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		return err
	}
	for start := time.Now(); time.Since(start) < 1500*time.Millisecond; {
		version()
	}
	pprof.StopCPUProfile()
	return f.Close()
}
