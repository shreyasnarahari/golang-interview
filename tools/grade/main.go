// Command grade checks that every reference solution passes its test suite and
// that every known-wrong implementation (a mutant) fails it. It also grades the
// learner's own work.
//
//	go run ./tools/grade                          check all solutions and mutants
//	go run ./tools/grade -unit lifetimes          check the parts of one unit
//	go run ./tools/grade -solutions -count 100    check only the solutions, 100 times
//
//	go run ./tools/grade -mine lifetimes/build    grade your own work
//	go run ./tools/grade -tests testing/build     grade the tests that you wrote
//	go run ./tools/grade -debug debug/01          grade your repair of a program
//
// The file grading/P.json says how the directory P is graded (see Spec). A
// directory has one test suite, kept beside the stub. The solution is graded by
// swapping it in for the stub with go build's -overlay flag, so the files on
// disk never change.
//
// The exit status is 0 when everything is as it should be, 1 when a solution
// fails or a mutant survives, and 2 when a spec is wrong: a mutant whose "old"
// text is stale, for example, or one that does not compile. (go run itself
// always exits with 1 when the program fails.)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"strings"

	"golang-interview/tools/internal/repo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("grade", flag.ContinueOnError)
	flags.SetOutput(stderr)
	unit := flags.String("unit", "", "limit the run to one `unit`, such as lifetimes or debug/01")
	solutions := flags.Bool("solutions", false, "check only the solutions")
	count := flags.Int("count", 0, "run each suite `n` times instead of the count in the spec")
	timeout := flags.Duration("timeout", 0, "allow each suite this much `time` instead of the limit in the spec")
	least := flags.Int("min-mutants", 0, "require at least `n` mutants of every unit such as 2-concurrency/lifetimes, over all of its parts")
	own := flags.String("mine", "", "grade your own work in one `unit`")
	tests := flags.String("tests", "", "grade the tests that you wrote in one `unit`")
	debug := flags.String("debug", "", "grade your repair of the program in one `unit`")
	hints := flags.Bool("hints", false, "with -tests, say what is wrong with the mutants that survive")
	root := flags.String("root", "", "the `directory` that contains grading/ (default: the module root)")
	if err := flags.Parse(args); err != nil {
		return int(statusSpecError)
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "grade:", err)
		return int(statusSpecError)
	}
	if flags.NArg() > 0 {
		return fail(fmt.Errorf("unexpected argument %q", flags.Arg(0)))
	}
	query, modes := "", 0
	for _, q := range []string{*unit, *own, *tests, *debug} {
		if q != "" {
			query = q
			modes++
		}
	}
	if modes > 1 {
		return fail(errors.New("use only one of -unit, -mine, -tests and -debug"))
	}

	if *root == "" {
		dir, err := repo.Root()
		if err != nil {
			return fail(err)
		}
		*root = dir
	}
	units, err := discover(*root)
	if err != nil {
		return fail(err)
	}
	inUnit := mutantsByUnit(units) // before pick, which may leave out some parts of a unit
	if query != "" {
		units = pick(units, query, func(u *Unit) bool {
			return (*tests == "" || u.Spec.Pass > 0) && (*debug == "" || u.Spec.Fix != nil)
		})
		if len(units) == 0 {
			return fail(fmt.Errorf("no such unit: %q", query))
		}
	}
	if *timeout > 0 {
		for _, u := range units {
			u.Timeout = *timeout
		}
	}
	if len(units) == 0 {
		return fail(fmt.Errorf("no spec below %s/%s", *root, gradingDir))
	}

	tmp, err := os.MkdirTemp("", "grade-")
	if err != nil {
		return fail(err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	g := &grader{tmp: tmp, count: *count, slots: make(chan struct{}, jobs())}

	if query != "" && *unit == "" {
		worst := statusOK
		for _, u := range units {
			st, err := g.mine(ctx, stdout, u, *hints)
			if err != nil {
				return fail(err)
			}
			worst = max(worst, st)
		}
		return int(worst)
	}

	reports := make([]chan unitReport, len(units))
	for i, u := range units {
		reports[i] = make(chan unitReport, 1)
		go func() { reports[i] <- g.gradeUnit(ctx, u, !*solutions) }()
	}
	var total tally
	graded := make(map[string]bool) // units of which at least one part was graded
	for _, ch := range reports {
		rep := <-ch
		if ctx.Err() != nil {
			return fail(ctx.Err())
		}
		rep.print(stdout)
		if name, ok := unitOf(rep.unit.Name); ok {
			graded[name] = true
		}
		total.add(rep)
	}
	for _, name := range slices.Sorted(maps.Keys(graded)) {
		if n := inUnit[name]; n < *least {
			fmt.Fprintf(stdout, "FAIL %s has %d mutants; want at least %d\n", name, n, *least)
			total.worst = max(total.worst, statusFailed)
		}
	}
	fmt.Fprintln(stdout, total.String())
	return int(total.worst)
}

// unitOf returns the unit that a part belongs to: 2-concurrency/lifetimes for
// 2-concurrency/lifetimes/build. Programs such as debug/01-job-queue-stops have no parts.
func unitOf(part string) (string, bool) {
	parts := strings.SplitN(part, "/", 3)
	if len(parts) < 3 {
		return "", false
	}
	return parts[0] + "/" + parts[1], true
}

// mutantsByUnit counts the mutants of each unit over all of its parts.
func mutantsByUnit(units []*Unit) map[string]int {
	n := make(map[string]int)
	for _, u := range units {
		if name, ok := unitOf(u.Name); ok {
			n[name] += len(u.Spec.Mutants)
		}
	}
	return n
}

// jobs is how many suites may build or run at once. It is low on purpose:
// some suites measure real time, and an overloaded machine makes them flaky.
func jobs() int {
	return max(1, min(4, runtime.NumCPU()/2))
}

// pick returns the units that query names and keep accepts.
func pick(units []*Unit, query string, keep func(*Unit) bool) []*Unit {
	var found []*Unit
	for _, u := range units {
		if repo.Match(u.Name, query) && keep(u) {
			found = append(found, u)
		}
	}
	return found
}
