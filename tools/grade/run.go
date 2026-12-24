package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// suite is a compiled test binary for one implementation of a unit.
type suite struct {
	bin     string
	dir     string // the package directory, where go test would run the binary
	timeout time.Duration
	alone   bool
}

// machine is held for reading by every running suite, and for writing by one that needs
// the machine for itself. It is held for a single process at a time, so that a long
// series of runs does not keep others waiting until its end.
var machine sync.RWMutex

// buildError is a compile failure. It is kept apart from a test failure,
// because a mutant that does not compile proves nothing about the suite.
type buildError struct{ output string }

func (e *buildError) Error() string {
	if e.output == noTests {
		return noTests
	}
	return "does not compile:\n" + e.output
}

// noTests is the output of a package without tests, which go test accepts.
const noTests = "there is no test yet"

// build compiles the unit's suite with the files of o swapped in, and with -race
// unless the spec says otherwise.
func (u *Unit) build(ctx context.Context, tmp string, o overlay) (*suite, error) {
	work, err := os.MkdirTemp(tmp, "build-")
	if err != nil {
		return nil, err
	}
	s := &suite{
		bin:     filepath.Join(work, "suite.test"),
		dir:     u.path(u.Spec.Package),
		timeout: u.Timeout,
		alone:   u.Spec.Exclusive,
	}
	args := []string{"test", "-c", "-o", s.bin}
	if !u.Spec.NoRace {
		args = append(args, "-race")
	}
	if len(o) > 0 {
		data, err := json.Marshal(map[string]any{"Replace": o})
		if err != nil {
			return nil, err
		}
		file := filepath.Join(work, "overlay.json")
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return nil, err
		}
		args = append(args, "-overlay", file)
	}
	cmd := exec.CommandContext(ctx, "go", append(args, u.Spec.Package)...)
	cmd.Dir = u.Dir
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, &buildError{strings.TrimSpace(string(out))}
	}
	// go test -c succeeds without writing a binary when there are no tests.
	if _, err := os.Stat(s.bin); err != nil {
		return nil, &buildError{noTests}
	}
	return s, nil
}

// outcome is the result of running a suite.
type outcome struct {
	failed   bool
	timedOut bool
	// tests holds the top-level tests that failed or were running at the end.
	tests  []string
	output string
}

var (
	runLine     = regexp.MustCompile(`(?m)^=== RUN\s+([^\s/]+)$`)
	failLine    = regexp.MustCompile(`(?m)^--- FAIL: ([^\s/]+) \(`)
	runningLine = regexp.MustCompile(`(?m)^\t([^\s/]+)\S* \(\d\S*\)$`)
)

// run executes the suite count times in random order. A non-empty test limits
// it to that top-level test. With failFast it stops at the first failure.
func (s *suite) run(ctx context.Context, count int, test string, failFast bool) (outcome, error) {
	if s.alone {
		machine.Lock()
		defer machine.Unlock()
	} else {
		machine.RLock()
		defer machine.RUnlock()
	}
	args := []string{
		"-test.v",
		"-test.shuffle=on",
		fmt.Sprintf("-test.failfast=%t", failFast),
		"-test.paniconexit0",
		fmt.Sprintf("-test.count=%d", count),
		fmt.Sprintf("-test.timeout=%s", s.timeout),
	}
	if test != "" {
		args = append(args, "-test.run=^"+regexp.QuoteMeta(test)+"$")
	}
	// The binary enforces its own timeout. This one is for a binary that
	// cannot, and it is long enough never to fire first.
	hard, cancel := context.WithTimeout(ctx, s.timeout+20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(hard, s.bin, args...)
	cmd.Dir = s.dir
	cmd.WaitDelay = 5 * time.Second
	data, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return outcome{}, ctx.Err()
	}

	out := outcome{output: string(data)}
	if err == nil {
		return out, nil
	}
	if _, ok := errors.AsType[*exec.ExitError](err); !ok && hard.Err() == nil {
		return outcome{}, err
	}
	out.failed = true
	out.timedOut = hard.Err() != nil || strings.Contains(out.output, "panic: test timed out after ")
	out.tests = blame(out.output, out.timedOut)
	return out, nil
}

// blame names the tests responsible for a failed run.
func blame(output string, timedOut bool) []string {
	if timedOut {
		// The testing package lists what was still running:
		//	running tests:
		//		TestName (30s)
		if _, list, ok := strings.Cut(output, "\trunning tests:\n"); ok {
			list, _, _ = strings.Cut(list, "\n\n")
			return names(runningLine, strings.ReplaceAll(list, "\t\t", "\t"))
		}
	}
	if tests := names(failLine, output); len(tests) > 0 {
		return tests
	}
	// A panic outside the test's own goroutine kills the process before the
	// testing package can report anything, so blame the last test started.
	if tests := names(runLine, output); len(tests) > 0 {
		return tests[len(tests)-1:]
	}
	return nil
}

// names returns the distinct first groups of re's matches, in order.
func names(re *regexp.Regexp, s string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// repeat runs the suite until it has run total times or failed. It starts a
// new process every batch runs, so a hang in run 7 of 100 is reported after
// one timeout and not after a hundred.
func (s *suite) repeat(ctx context.Context, total, batch int, failFast bool) (outcome, error) {
	for done := 0; done < total; done += batch {
		out, err := s.run(ctx, min(batch, total-done), "", failFast)
		if err != nil || out.failed {
			return out, err
		}
	}
	return outcome{}, nil
}

// list returns the names of the suite's top-level tests in source order.
func (s *suite) list(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, s.bin, "-test.list=.")
	cmd.Dir = s.dir
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing tests: %w", err)
	}
	var tests []string
	for line := range strings.Lines(string(data)) {
		name := strings.TrimSpace(line)
		if strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Fuzz") || strings.HasPrefix(name, "Example") {
			tests = append(tests, name)
		}
	}
	return tests, nil
}
