// Command measure runs every litmus program with the race detector and prints what
// it said. The race detector is evidence and not proof: it can only report a race
// that the run contained. Here, each racy program shows its race in every run.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	litmus "golang-interview/2-concurrency/memory-model/drill"
)

func main() {
	if err := measure(); err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

func measure() error {
	dir, err := os.MkdirTemp("", "litmus-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	bin := filepath.Join(dir, "run")
	if out, err := exec.Command("go", "build", "-race", "-o", bin, "golang-interview/2-concurrency/memory-model/drill/run").CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	results := make(map[string]string)
	for i := range litmus.Programs {
		verdict := "silent"
		for range 3 {
			out, _ := exec.Command(bin, strconv.Itoa(i+1)).CombinedOutput() // a race sets the exit code
			if bytes.Contains(out, []byte("WARNING: DATA RACE")) {
				verdict = "reported"
				break
			}
		}
		results[fmt.Sprintf("P%02d with -race", i+1)] = verdict
	}
	return json.NewEncoder(os.Stdout).Encode(results)
}
