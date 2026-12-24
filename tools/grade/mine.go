package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// todo matches the panic of a stub that has not been implemented. The panic
// can also reach the output through fmt, which prints it as (PANIC=...).
var todo = regexp.MustCompile(`TODO: (implement [^\n\[)]+)`)

// noise matches lines that repeat what the checklist already says.
var noise = regexp.MustCompile(`^(=== |--- |\s+--- |FAIL$|PASS$|ok\s|exit status|-test\.shuffle)`)

// mine grades the learner's own code. Each top-level test runs in a process of
// its own, so one unimplemented stub cannot hide the other results.
func mine(ctx context.Context, w io.Writer, u *Unit, tmp string, count int) (status, error) {
	s, err := u.build(ctx, tmp, nil)
	if e, ok := errors.AsType[*buildError](err); ok {
		fmt.Fprintf(w, "%s %s\n", u.Name, e)
		return statusFailed, nil
	}
	if err != nil {
		return statusSpecError, err
	}
	defer func() { _ = os.Remove(s.bin) }()

	tests, err := s.list(ctx)
	if err != nil {
		return statusSpecError, err
	}
	if count <= 0 {
		count = u.Spec.Count
	}

	fmt.Fprintln(w, u.Name)
	passed := 0
	for _, name := range tests {
		out, err := s.run(ctx, count, name, true)
		if err != nil {
			return statusSpecError, err
		}
		if !out.failed {
			passed++
			fmt.Fprintf(w, "  PASS  %s\n", name)
			continue
		}
		if m := todo.FindStringSubmatch(out.output); m != nil {
			fmt.Fprintf(w, "  TODO  %-44s %s\n", name, strings.TrimSpace(m[1]))
			continue
		}
		detail := ""
		if out.timedOut {
			detail = fmt.Sprintf("  (timed out after %v)", u.Timeout)
		}
		fmt.Fprintf(w, "  FAIL  %s%s\n", name, detail)
		if msg := reason(out.output); msg != "" {
			fmt.Fprintln(w, indent(msg, "          "))
		}
	}
	fmt.Fprintf(w, "%d of %d tests pass\n", passed, len(tests))
	if passed < len(tests) {
		return statusFailed, nil
	}
	return statusOK, nil
}

// reason returns the part of a failed test's output that says what went wrong.
func reason(output string) string {
	var keep []string
	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" || noise.MatchString(line) {
			continue
		}
		keep = append(keep, line)
	}
	const limit = 12
	if len(keep) > limit {
		keep = append(keep[:limit], fmt.Sprintf("... %d more lines", len(keep)-limit))
	}
	return strings.Join(keep, "\n")
}
