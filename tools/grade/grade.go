package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// status classifies one graded implementation. The order is by severity, so
// the worst status of a run decides the exit code.
type status int

const (
	statusOK        status = iota
	statusFailed           // a solution fails its suite, or a mutant survives
	statusSpecError        // the spec is wrong, so nothing was proved
)

type kind int

const (
	kindSolution   kind = iota // must pass
	kindMutant                 // must fail
	kindOriginal               // the broken program, which must fail the hidden check
	kindRegression             // the solution's regression test
)

// result is the outcome for one implementation.
type result struct {
	kind   kind
	name   string
	status status
	detail string // one line
	output string // shown below the line when set
}

// unreadable turns r into a report that the spec is wrong.
func (r result) unreadable(err error) result {
	r.status, r.detail, r.output = statusSpecError, "cannot be graded", err.Error()
	return r
}

type unitReport struct {
	unit    *Unit
	results []result // the solution first
	skipped int      // checks left out because the solution fails
}

// grader checks units against their solutions and mutants.
type grader struct {
	tmp   string
	count int           // overrides the count in the spec when positive
	slots chan struct{} // limits how many suites build or run at once
}

// gradeUnit checks the solution first. If it fails, the rest is skipped: a
// suite that rejects correct code says nothing by rejecting wrong code.
func (g *grader) gradeUnit(ctx context.Context, u *Unit, mutants bool) unitReport {
	rep := unitReport{unit: u, results: []result{g.gradeSolution(ctx, u)}}
	if !mutants {
		return rep
	}
	var checks []func() result
	if fix := u.Spec.Fix; fix != nil {
		checks = append(checks, func() result { return g.gradeOriginal(ctx, u) })
		if fix.Regression != "" {
			checks = append(checks, func() result { return g.gradeRegression(ctx, u) })
		}
	}
	for _, m := range u.Spec.Mutants {
		checks = append(checks, func() result { return g.gradeMutant(ctx, u, m) })
	}
	if rep.results[0].status != statusOK {
		rep.skipped = len(checks)
		return rep
	}
	more := make([]result, len(checks))
	var wg sync.WaitGroup
	for i, check := range checks {
		wg.Go(func() { more[i] = check() })
	}
	wg.Wait()
	rep.results = append(rep.results, more...)
	return rep
}

func (g *grader) gradeSolution(ctx context.Context, u *Unit) result {
	r := result{name: "solution"}
	o, err := u.solved()
	if err != nil {
		return r.unreadable(err)
	}
	out, err := g.try(ctx, u, o, true)
	switch {
	case err != nil:
		return r.unreadable(err)
	case out.failed:
		r.status, r.detail, r.output = statusFailed, "fails "+describe(out), out.output
	}
	return r
}

// gradeOriginal checks that the hidden check rejects the broken program.
func (g *grader) gradeOriginal(ctx context.Context, u *Unit) result {
	r := result{kind: kindOriginal, name: "original"}
	o, err := u.checked()
	if err != nil {
		return r.unreadable(err)
	}
	out, err := g.try(ctx, u, u.broken(o), false)
	return r.reject(out, err, "PASSES the hidden check, so there is nothing to find")
}

// gradeRegression checks that the solution's regression test passes on the
// solution and fails on the broken program.
func (g *grader) gradeRegression(ctx context.Context, u *Unit) result {
	r := result{kind: kindRegression, name: "regression test"}
	o, err := u.onlyTest(u.path(u.Spec.Fix.Regression))
	if err != nil {
		return r.unreadable(err)
	}
	for stub, solution := range u.Spec.Replace {
		o[u.path(stub)] = u.path(solution)
	}
	out, err := g.try(ctx, u, o, true)
	if err != nil {
		return r.unreadable(err)
	}
	if out.failed {
		r.status, r.detail, r.output = statusFailed, "fails on the solution: "+describe(out), out.output
		return r
	}
	out, err = g.try(ctx, u, u.broken(o), false)
	return r.reject(out, err, "PASSES on the original, so it would not have caught the bug")
}

func (g *grader) gradeMutant(ctx context.Context, u *Unit, m Mutant) result {
	r := result{kind: kindMutant, name: "mutant " + m.Name}
	o, err := u.solved()
	if err != nil {
		return r.unreadable(err)
	}
	if err := g.mutate(u, m, o); err != nil {
		return r.unreadable(err)
	}
	// Run on after the first failure, to learn every test that rejects it.
	out, err := g.try(ctx, u, o, false)
	return r.reject(out, err, "SURVIVED: "+m.Why)
}

// mutate writes the mutant to a temporary file and adds it to o.
func (g *grader) mutate(u *Unit, m Mutant, o overlay) error {
	target, src, err := u.render(m)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(g.tmp, "mutant-")
	if err != nil {
		return err
	}
	file := filepath.Join(dir, filepath.Base(target))
	if err := os.WriteFile(file, src, 0o644); err != nil {
		return err
	}
	o[target] = file
	return nil
}

// reject fills in r for an implementation that has to fail its suite.
func (r result) reject(out outcome, err error, survived string) result {
	switch {
	case err != nil:
		return r.unreadable(err)
	case !out.failed:
		r.status, r.detail = statusFailed, survived
	case len(out.tests) == 0 && !strings.Contains(out.output, "=== RUN"):
		// It died in an init function or in TestMain, so no test judged it.
		return r.unreadable(errors.New("the test binary failed before any test ran:\n" + out.output))
	case r.kind == kindMutant:
		r.detail = "killed by " + describe(out)
	default:
		r.detail = "fails " + describe(out)
	}
	if r.kind == kindRegression && r.status == statusOK {
		r.detail = "passes on the solution, " + r.detail + " on the original"
	}
	return r
}

// try builds the unit with o and runs its suite.
func (g *grader) try(ctx context.Context, u *Unit, o overlay, failFast bool) (outcome, error) {
	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	case <-ctx.Done():
		return outcome{}, ctx.Err()
	}
	s, err := u.build(ctx, g.tmp, o)
	if err != nil {
		return outcome{}, err
	}
	defer func() { _ = os.Remove(s.bin) }()
	count := u.Spec.Count
	if g.count > 0 {
		count = g.count
	}
	return s.repeat(ctx, count, u.Spec.Count, failFast)
}

func describe(out outcome) string {
	s := "the test process"
	if n := len(out.tests); n > 3 {
		s = fmt.Sprintf("%s and %d more", strings.Join(out.tests[:3], ", "), n-3)
	} else if n > 0 {
		s = strings.Join(out.tests, ", ")
	}
	switch {
	case out.timedOut:
		s += " (timed out)"
	case strings.Contains(out.output, "WARNING: DATA RACE"):
		s += " (data race)"
	}
	return s
}

// tally adds up the results of a run.
type tally struct {
	units, failing         int
	mutants, killed, lived int
	broken                 int // broken programs that fail as they should
	specErrors             int
	worst                  status
}

func (t *tally) add(rep unitReport) {
	t.units++
	for _, r := range rep.results {
		t.worst = max(t.worst, r.status)
		if r.kind == kindMutant {
			t.mutants++
		}
		switch {
		case r.status == statusSpecError:
			t.specErrors++
		case r.kind == kindMutant && r.status == statusFailed:
			t.lived++
		case r.kind == kindMutant:
			t.killed++
		case r.status == statusFailed:
			t.failing++
		case r.kind == kindOriginal:
			t.broken++
		}
	}
}

func (t *tally) String() string {
	s := fmt.Sprintf("grade: %d units, %d failing solutions, %d mutants, %d killed, %d survivors, %d spec errors",
		t.units, t.failing, t.mutants, t.killed, t.lived, t.specErrors)
	if t.broken > 0 {
		s += fmt.Sprintf(", %d broken programs", t.broken)
	}
	return s
}

func (rep unitReport) print(w io.Writer) {
	fmt.Fprintln(w, rep.unit.Name)
	for _, r := range rep.results {
		r.print(w)
	}
	if rep.skipped > 0 {
		fmt.Fprintf(w, "  --    %d other checks skipped\n", rep.skipped)
	}
}

func (r result) print(w io.Writer) {
	label := "ok  "
	switch r.status {
	case statusFailed:
		label = "FAIL"
	case statusSpecError:
		label = "SPEC"
	}
	fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf("  %s  %-34s %s", label, r.name, r.detail), " "))
	if r.output != "" {
		fmt.Fprintln(w, indent(lastLines(r.output, 40), "        "))
	}
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = append([]string{fmt.Sprintf("... %d lines omitted", len(lines)-n)}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n")
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
