// Command grade checks that every reference solution passes its test suite and
// that every known-wrong implementation (a mutant) fails it. It also grades the
// learner's own code.
//
//	go run ./tools/grade                      check all solutions and mutants
//	go run ./tools/grade -unit 07             check one unit
//	go run ./tools/grade -solutions           skip the mutants
//	go run ./tools/grade -solutions -count 100
//	go run ./tools/grade -mine 07             grade your own code
//
// A unit is any directory with a grade.json (see Spec). It has one test suite,
// kept beside the stub. The solution is graded by swapping it in for the stub
// with go build's -overlay flag, so the files on disk never change.
//
// The exit status is 0 when everything is as it should be, 1 when a solution
// fails or a mutant survives, and 2 when a grade.json is wrong: a mutant whose
// "old" text is stale, for example, or one that does not compile. (go run
// itself always exits with 1 when the program fails.)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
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
	unit := flags.String("unit", "", "limit the run to one `unit`, such as 07 or job-queue")
	solutions := flags.Bool("solutions", false, "check only the solutions")
	count := flags.Int("count", 0, "run each suite `n` times instead of the count in grade.json")
	own := flags.String("mine", "", "grade your own code in one `unit`")
	root := flags.String("root", "", "look for units below this `directory` (default: the module root)")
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

	if *root == "" {
		dir, err := moduleRoot()
		if err != nil {
			return fail(err)
		}
		*root = dir
	}
	units, err := discover(*root)
	if err != nil {
		return fail(err)
	}
	if query := *unit + *own; query != "" {
		if *unit != "" && *own != "" {
			return fail(errors.New("use either -unit or -mine"))
		}
		if units, err = pick(units, query); err != nil {
			return fail(err)
		}
	}
	if len(units) == 0 {
		return fail(fmt.Errorf("no grade.json below %s", *root))
	}

	tmp, err := os.MkdirTemp("", "grade-")
	if err != nil {
		return fail(err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	if *own != "" {
		st, err := mine(ctx, stdout, units[0], tmp, *count)
		if err != nil {
			return fail(err)
		}
		return int(st)
	}

	g := &grader{tmp: tmp, count: *count, slots: make(chan struct{}, jobs())}
	reports := make([]chan unitReport, len(units))
	for i, u := range units {
		reports[i] = make(chan unitReport, 1)
		go func() { reports[i] <- g.gradeUnit(ctx, u, !*solutions) }()
	}
	var total tally
	for _, ch := range reports {
		rep := <-ch
		if ctx.Err() != nil {
			return fail(ctx.Err())
		}
		rep.print(stdout)
		total.add(rep)
	}
	fmt.Fprintln(stdout, total.String())
	return int(total.worst)
}

// jobs is how many suites may build or run at once. It is low on purpose:
// some suites measure real time, and an overloaded machine makes them flaky.
func jobs() int {
	return max(1, min(4, runtime.NumCPU()/2))
}

// pick returns the single unit that query names.
func pick(units []*Unit, query string) ([]*Unit, error) {
	var found []*Unit
	for _, u := range units {
		if u.matches(query) {
			found = append(found, u)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no unit named %q", query)
	case 1:
		return found, nil
	default:
		return nil, fmt.Errorf("%q names %d units, including %s and %s", query, len(found), found[0].Name, found[1].Name)
	}
}

// moduleRoot returns the nearest parent directory with a go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside a Go module")
		}
		dir = parent
	}
}
