// Command measure prints the facts that the lab asks about. Read it after you have
// written down your predictions.
package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	facts, err := measure()
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(facts)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

const waiting = 1000

func measure() (map[string]float64, error) {
	facts := make(map[string]float64)
	var err error

	facts["threads-network"], err = newThreads(func() error {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		for range waiting {
			client, err := net.Dial("tcp", ln.Addr().String())
			if err != nil {
				return err
			}
			server, err := ln.Accept()
			if err != nil {
				return err
			}
			go func() {
				_, _ = client.Read(make([]byte, 1)) // nobody ever writes
				_ = server.Close()
			}()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	facts["threads-mutex"], _ = newThreads(func() error {
		var mu sync.Mutex
		mu.Lock()
		for range waiting {
			go func() {
				mu.Lock()
				defer mu.Unlock()
			}()
		}
		return nil
	})

	facts["threads-syscall"], err = newThreads(func() error {
		var pipe [2]int
		if err := syscall.Pipe(pipe[:]); err != nil {
			return err
		}
		for range waiting {
			go func() { _, _ = syscall.Read(pipe[0], make([]byte, 1)) }()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	runtime.GOMAXPROCS(1)
	facts["runs-first"] = runsFirst()
	facts["endless-loop"] = afterEndlessLoop()
	return facts, nil
}

// newThreads returns how many threads exist after start that did not exist before.
func newThreads(start func() error) (float64, error) {
	threads := func() uint64 {
		s := []metrics.Sample{{Name: "/sched/threads/total:threads"}}
		metrics.Read(s)
		return s[0].Value.Uint64()
	}
	before := threads()
	if err := start(); err != nil {
		return 0, err
	}
	time.Sleep(500 * time.Millisecond) // until they all wait
	return float64(threads() - before), nil
}

func runsFirst() float64 {
	order := make(chan int, 5)
	for i := range 5 {
		go func() { order <- i }()
	}
	return float64(<-order)
}

// afterEndlessLoop returns the median of a few rounds. The loop contains no function
// call, so nothing but a signal can interrupt it.
func afterEndlessLoop() (ms float64) {
	var rounds []float64
	for range 7 {
		var stop atomic.Bool
		started := make(chan time.Time, 1)
		go func() {
			started <- time.Now()
			for x := 0; !stop.Load(); x++ {
			}
		}()
		begin := <-started // the loop has the only P from here on, until it is stopped
		rounds = append(rounds, float64(time.Since(begin).Microseconds())/1000)
		stop.Store(true)
	}
	slices.Sort(rounds)
	return rounds[len(rounds)/2]
}
