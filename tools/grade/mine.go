package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"strings"
	"sync"
)

// todo matches the panic of a stub that has not been implemented. The panic
// can also reach the output through fmt, which prints it as (PANIC=...).
var todo = regexp.MustCompile(`TODO: (implement [^\n\[)]+)`)

// noise matches lines that repeat what the checklist already says.
var noise = regexp.MustCompile(`^(=== |--- |\s+--- |FAIL$|PASS$|ok\s|exit status|-test\.shuffle)`)

// mine grades the learner's own work, in the way that the unit asks for.
func (g *grader) mine(ctx context.Context, w io.Writer, u *Unit, hints bool) (status, error) {
	fmt.Fprintln(w, u.Name)
	switch {
	case u.Spec.Pass > 0:
		return g.mineTests(ctx, w, u, hints)
	case u.Spec.Fix != nil:
		return g.mineFix(ctx, w, u)
	default:
		return g.mineCode(ctx, w, u, nil)
	}
}

// mineCode runs a suite against the learner's code. Each top-level test runs in
// a process of its own, so one unimplemented stub cannot hide the others.
func (g *grader) mineCode(ctx context.Context, w io.Writer, u *Unit, o overlay) (status, error) {
	s, err := u.build(ctx, g.tmp, o)
	if e, ok := errors.AsType[*buildError](err); ok {
		fmt.Fprintf(w, "  FAIL  %s\n", indent(e.Error(), "        ")[8:])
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
	passed := 0
	for _, name := range tests {
		out, err := s.run(ctx, max(g.count, u.Spec.Count), name, true)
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
			detail = fmt.Sprintf("  (timed out after %v)", s.timeout)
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

// times is how often the suite runs in total.
func (g *grader) times(u *Unit) int {
	if g.count > 0 {
		return g.count
	}
	return u.Spec.Count * u.Spec.Repeat
}

// mineTests scores the learner's tests: they must accept the correct code and
// reject enough of the mutants. The mutants stay anonymous unless hints is set.
func (g *grader) mineTests(ctx context.Context, w io.Writer, u *Unit, hints bool) (status, error) {
	base := u.reference()
	out, err := g.try(ctx, u, base, true)
	if e, ok := errors.AsType[*buildError](err); ok {
		fmt.Fprintf(w, "  FAIL  your tests: %s\n", e)
		return statusFailed, nil
	}
	if err != nil {
		return statusSpecError, err
	}
	if out.failed {
		fmt.Fprintf(w, "  FAIL  your tests reject the correct code: %s\n", describe(out))
		fmt.Fprintln(w, indent(reason(out.output), "          "))
		return statusFailed, nil
	}
	fmt.Fprintf(w, "  PASS  your tests accept the correct code (%d runs)\n", g.times(u))

	results := make([]result, len(u.Spec.Mutants))
	var wg sync.WaitGroup
	for i, m := range u.Spec.Mutants {
		wg.Go(func() {
			r := result{kind: kindMutant, name: fmt.Sprintf("mutant %d", i+1)}
			o := maps.Clone(base)
			if err := g.mutate(u, m, o); err != nil {
				results[i] = r.unreadable(err)
				return
			}
			out, err := g.try(ctx, u, o, true)
			survived := "SURVIVED"
			if hints {
				survived += ": " + m.Why
			}
			results[i] = r.reject(out, err, survived)
		})
	}
	wg.Wait()
	killed := 0
	for _, r := range results {
		if r.status == statusSpecError {
			return statusSpecError, fmt.Errorf("%s: %s", r.name, r.output)
		}
		if r.status == statusOK {
			killed++
		}
		r.print(w)
	}
	fmt.Fprintf(w, "%d of %d mutants killed; %d needed\n", killed, len(results), u.Spec.Pass)
	if killed < len(results) && !hints {
		fmt.Fprintln(w, "Add -hints to see what is wrong with the survivors.")
	}
	worst := statusOK
	if killed < u.Spec.Pass {
		worst = statusFailed
	}
	if len(base) == 0 {
		return worst, nil
	}
	// Up to here, the tests were judged. Now they judge the learner's own code.
	fmt.Fprintln(w, "your tests on your own code:")
	st, err := g.mineCode(ctx, w, u, nil)
	return max(worst, st), err
}

// mineFix judges the learner's repair of a broken program: the hidden check,
// then the learner's regression test on both versions, then the diagnosis.
func (g *grader) mineFix(ctx context.Context, w io.Writer, u *Unit) (status, error) {
	o, err := u.checked()
	if err != nil {
		return statusSpecError, err
	}
	fmt.Fprintln(w, "hidden check on your version:")
	worst, err := g.mineCode(ctx, w, u, o)
	if err != nil {
		return worst, err
	}
	if u.Spec.Fix.Regression != "" {
		st, err := g.mineRegression(ctx, w, u)
		if err != nil {
			return st, err
		}
		worst = max(worst, st)
	}
	if r := u.Spec.Fix.report(); r != nil {
		fmt.Fprintln(w, r.File+":")
		if missing := r.missing(u.path(r.File)); len(missing) > 0 {
			fmt.Fprintf(w, "  FAIL  write something under: %s\n", strings.Join(missing, ", "))
			worst = max(worst, statusFailed)
		} else {
			fmt.Fprintln(w, "  PASS  complete; compare it with the one in the solution directory")
		}
	}
	return worst, nil
}

// mineRegression runs the learner's own test on both versions of the program.
func (g *grader) mineRegression(ctx context.Context, w io.Writer, u *Unit) (status, error) {
	worst := statusOK

	fmt.Fprintln(w, "your regression test:")
	fail := func(format string, args ...any) {
		worst = statusFailed
		fmt.Fprintf(w, "  FAIL  "+format+"\n", args...)
	}
	out, err := g.try(ctx, u, nil, true)
	switch e, ok := errors.AsType[*buildError](err); {
	case ok:
		fail("%s", indent(e.Error(), "        ")[8:])
	case err != nil:
		return statusSpecError, err
	case out.failed:
		fail("rejects your fix: %s", describe(out))
		fmt.Fprintln(w, indent(reason(out.output), "          "))
	default:
		fmt.Fprintln(w, "  PASS  accepts your fix")
	}
	if _, ok := errors.AsType[*buildError](err); !ok {
		out, err = g.try(ctx, u, u.broken(make(overlay)), false)
		switch e, ok := errors.AsType[*buildError](err); {
		case ok:
			fail("must compile with the original too. It %s", e)
		case err != nil:
			return statusSpecError, err
		case !out.failed:
			fail("passes on the original, so it would not have caught the bug")
		default:
			fmt.Fprintf(w, "  PASS  rejects the original: %s\n", describe(out))
		}
	}
	return worst, nil
}

// report returns what the learner has to write, or nil.
func (f *Fix) report() *Report {
	if f.Report == nil && f.Regression != "" {
		return &Report{File: "DIAGNOSIS.md", Parts: []string{"Root cause", "Evidence", "Why this fix is enough"}}
	}
	return f.Report
}

// missing returns the headings that the file lacks or leaves empty.
func (r *Report) missing(path string) []string {
	data, _ := os.ReadFile(path) // a missing file lacks every heading
	filled := make(map[string]bool)
	heading := ""
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if h, ok := strings.CutPrefix(line, "## "); ok {
			heading = strings.ToLower(h)
		} else if line != "" {
			filled[heading] = true
		}
	}
	var missing []string
	for _, part := range r.Parts {
		if !filled[strings.ToLower(part)] {
			missing = append(missing, `"## `+part+`"`)
		}
	}
	return missing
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
