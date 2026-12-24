// Command measure checks those answers of the drill that can be measured.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const unit = "golang-interview/4-engineering/profiling/drill"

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

func measure() (map[string]any, error) {
	facts := map[string]any{"false-sharing": falseSharing()}

	// Work that takes less than a nanosecond has not been done.
	out, err := exec.Command("go", "test", "-run", "^$", "-bench", "A_Mix", "-benchtime", "100ms", unit).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, out)
	}
	m := regexp.MustCompile(`([\d.]+) ns/op`).FindSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("no result in:\n%s", out)
	}
	ns, err := strconv.ParseFloat(string(m[1]), 64)
	if err != nil {
		return nil, err
	}
	facts["bench-a"] = "valid"
	if ns < 1 {
		facts["bench-a"] = "dead code"
	}

	dir, err := os.MkdirTemp("", "profiles-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if out, err := exec.Command("go", "run", unit+"/profiles", dir).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w\n%s", err, out)
	}
	more, less, err := extremes(filepath.Join(dir, "old.pprof"), filepath.Join(dir, "new.pprof"))
	if err != nil {
		return nil, err
	}
	facts["diff-more"], facts["diff-less"] = more, less
	return facts, nil
}

// extremes returns the functions whose cost has grown and shrunk the most.
func extremes(before, after string) (more, less string, err error) {
	out, err := exec.Command("go", "tool", "pprof", "-top", "-cum", "-nodecount=1000", "-unit=ms",
		"-focus=main.(decode|validate|enrich|encode)", "-diff_base", before, after).Output()
	if err != nil {
		return "", "", err
	}
	var highest, lowest float64
	line := regexp.MustCompile(`(?m)(-?[\d.]+)(?:ms)?\s+-?[\d.]+%\s+main\.(decode|validate|enrich|encode)$`)
	for _, m := range line.FindAllSubmatch(out, -1) {
		v, err := strconv.ParseFloat(string(m[1]), 64)
		if err != nil {
			return "", "", err
		}
		if v > highest {
			highest, more = v, string(m[2])
		}
		if v < lowest {
			lowest, less = v, string(m[2])
		}
	}
	return more, less, nil
}

// falseSharing compares four counters on one cache line with four that are apart.
func falseSharing() float64 {
	run := func(distance int) time.Duration {
		counters := make([]atomic.Int64, 8+4*distance)
		var wg sync.WaitGroup
		start := time.Now()
		for g := range 4 {
			c := &counters[4+g*distance]
			wg.Go(func() {
				for range 5_000_000 {
					c.Add(1)
				}
			})
		}
		wg.Wait()
		return time.Since(start)
	}
	best := func(distance int) time.Duration { return min(run(distance), run(distance), run(distance)) }
	return float64(best(1)) / float64(best(16))
}
