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
	statusSpecError        // grade.json is wrong, so nothing was proved
)

// result is the outcome for one solution or mutant.
type result struct {
	name   string
	status status
	detail string // one line
	output string // shown below the line when set
}

type unitReport struct {
	unit     *Unit
	solution result
	mutants  []result
}

// grader checks units against their solutions and mutants.
type grader struct {
	tmp   string
	count int           // overrides the count in grade.json when positive
	slots chan struct{} // limits how many suites build or run at once
}

// gradeUnit checks the solution first. If it fails, the mutants are skipped:
// a suite that rejects correct code says nothing by rejecting wrong code.
func (g *grader) gradeUnit(ctx context.Context, u *Unit, mutants bool) unitReport {
	rep := unitReport{unit: u, solution: g.gradeSolution(ctx, u)}
	if !mutants || rep.solution.status != statusOK {
		return rep
	}
	rep.mutants = make([]result, len(u.Spec.Mutants))
	var wg sync.WaitGroup
	for i, m := range u.Spec.Mutants {
		wg.Go(func() { rep.mutants[i] = g.gradeMutant(ctx, u, m) })
	}
	wg.Wait()
	return rep
}

func (g *grader) gradeSolution(ctx context.Context, u *Unit) result {
	r := result{name: "solution"}
	out, err := g.try(ctx, u, u.overlay(), true)
	switch {
	case err != nil:
		r.status, r.detail = statusSpecError, "cannot be graded"
		r.output = err.Error()
	case out.failed:
		r.status, r.detail = statusFailed, "fails "+describe(out)
		r.output = out.output
	}
	return r
}

func (g *grader) gradeMutant(ctx context.Context, u *Unit, m Mutant) result {
	r := result{name: m.Name}
	specError := func(err error) result {
		r.status, r.detail = statusSpecError, "cannot be graded"
		r.output = err.Error()
		return r
	}

	stub, src, err := u.render(m)
	if err != nil {
		return specError(err)
	}
	dir, err := os.MkdirTemp(g.tmp, "mutant-")
	if err != nil {
		return specError(err)
	}
	file := filepath.Join(dir, filepath.Base(stub))
	if err := os.WriteFile(file, src, 0o644); err != nil {
		return specError(err)
	}
	overlay := u.overlay()
	overlay[stub] = file

	// Run on after the first failure, to learn every test that rejects it.
	out, err := g.try(ctx, u, overlay, false)
	switch {
	case err != nil:
		return specError(err)
	case !out.failed:
		r.status, r.detail = statusFailed, "SURVIVED: "+m.Why
	case len(out.tests) == 0 && !strings.Contains(out.output, "=== RUN"):
		// It died in an init function or in TestMain, so no test judged it.
		r.output = out.output
		return specError(errors.New("the test binary failed before any test ran:\n" + out.output))
	default:
		r.detail = "killed by " + describe(out)
	}
	return r
}

// try builds the unit with overlay and runs its suite.
func (g *grader) try(ctx context.Context, u *Unit, overlay map[string]string, failFast bool) (outcome, error) {
	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	case <-ctx.Done():
		return outcome{}, ctx.Err()
	}
	s, err := u.build(ctx, g.tmp, overlay)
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
	specErrors             int
	worst                  status
}

func (t *tally) add(rep unitReport) {
	t.units++
	for i, r := range append([]result{rep.solution}, rep.mutants...) {
		t.worst = max(t.worst, r.status)
		if i > 0 {
			t.mutants++
		}
		switch {
		case r.status == statusSpecError:
			t.specErrors++
		case i == 0 && r.status == statusFailed:
			t.failing++
		case i > 0 && r.status == statusFailed:
			t.lived++
		case i > 0:
			t.killed++
		}
	}
}

func (t *tally) String() string {
	return fmt.Sprintf("grade: %d units, %d failing solutions, %d mutants, %d killed, %d survivors, %d spec errors",
		t.units, t.failing, t.mutants, t.killed, t.lived, t.specErrors)
}

func (rep unitReport) print(w io.Writer) {
	fmt.Fprintln(w, rep.unit.Name)
	for i, r := range append([]result{rep.solution}, rep.mutants...) {
		label := "ok  "
		switch r.status {
		case statusFailed:
			label = "FAIL"
		case statusSpecError:
			label = "SPEC"
		}
		name := r.name
		if i > 0 {
			name = "mutant " + name
		}
		fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf("  %s  %-34s %s", label, name, r.detail), " "))
		if r.output != "" {
			fmt.Fprintln(w, indent(lastLines(r.output, 40), "        "))
		}
	}
	if rep.solution.status != statusOK && len(rep.unit.Spec.Mutants) > 0 && rep.mutants == nil {
		fmt.Fprintf(w, "  --    %d mutants skipped\n", len(rep.unit.Spec.Mutants))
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
