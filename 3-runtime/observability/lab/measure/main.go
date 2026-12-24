// Command measure finds out what is wrong with the services by looking at metrics only.
// Read it after you have written down your predictions.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"time"

	"golang-interview/3-runtime/observability/lab/load"
)

func main() {
	var out any
	var err error
	if len(os.Args) == 2 {
		out, err = diagnose(os.Args[1]) // in a process of its own
	} else {
		out, err = all()
	}
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(out)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

type diagnosis struct {
	Problem string
	Listed  int // by the goroutineleak profile
}

func all() (map[string]any, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	facts := make(map[string]any)
	for _, service := range []string{"a", "b", "c"} {
		data, err := exec.Command(self, service).Output()
		if err != nil {
			return nil, err
		}
		var d diagnosis
		if err := json.Unmarshal(data, &d); err != nil {
			return nil, err
		}
		facts["problem-"+service] = d.Problem
		if service == "b" {
			facts["leaks-listed-b"] = d.Listed
		}
	}
	return facts, nil
}

func diagnose(service string) (diagnosis, error) {
	const d = 500 * time.Millisecond
	inUse, err := load.Run(service, d)
	if err != nil {
		return diagnosis{}, err
	}
	time.Sleep(20 * time.Millisecond)
	leaks := pprof.Lookup("goroutineleak")
	if leaks == nil {
		return diagnosis{}, errors.New("this version of Go has no goroutineleak profile")
	}
	runtime.GC() // updates the CPU classes
	s := []metrics.Sample{
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/sync/mutex/wait/total:seconds"},
		{Name: "/cpu/classes/gc/mark/assist:cpu-seconds"},
	}
	metrics.Read(s)
	result := diagnosis{Problem: "unknown"}
	cpu := d.Seconds() * float64(runtime.GOMAXPROCS(0))
	switch {
	case s[0].Value.Uint64() > 100:
		result.Problem = "goroutine leak"
	case s[1].Value.Float64() > cpu/4:
		result.Problem = "lock contention"
	case s[2].Value.Float64() > cpu/50:
		result.Problem = "allocation and GC assists"
	}
	result.Listed = leaks.Count()
	runtime.KeepAlive(inUse)
	return result, nil
}
