// Command record puts a service under load and writes everything that the runtime can
// tell about it into a directory.
//
//	go run ./3-runtime/observability/lab/record a /tmp/a
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"time"

	"golang-interview/3-runtime/observability/lab/load"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: record <a, b or c> <directory>")
		os.Exit(2)
	}
	if err := record(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "record:", err)
		os.Exit(1)
	}
}

func record(service, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	runtime.SetMutexProfileFraction(1) // both are off by default
	runtime.SetBlockProfileRate(1)
	cpu, err := os.Create(filepath.Join(dir, "cpu.pprof"))
	if err != nil {
		return err
	}
	tr, err := os.Create(filepath.Join(dir, "trace.out"))
	if err != nil {
		return err
	}
	if err := pprof.StartCPUProfile(cpu); err != nil {
		return err
	}
	inUse, err := load.Run(service, 2*time.Second)
	pprof.StopCPUProfile()
	if err != nil {
		return err
	}
	// The trace is separate and short, because it grows by megabytes per second.
	if err := trace.Start(tr); err != nil {
		return err
	}
	_, _ = load.Run(service, 100*time.Millisecond)
	trace.Stop()
	for _, name := range []string{"heap", "allocs", "goroutine", "goroutineleak", "mutex", "block"} {
		f, err := os.Create(filepath.Join(dir, name+".pprof"))
		if err != nil {
			return err
		}
		if err := pprof.Lookup(name).WriteTo(f, 0); err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	runtime.KeepAlive(inUse)
	fmt.Printf("wrote cpu, heap, allocs, goroutine, goroutineleak, mutex and block.pprof and trace.out to %s\n", dir)
	return cpu.Close()
}
