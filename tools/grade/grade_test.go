package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// grade runs the command on the fixture units and returns its exit code and
// standard output.
func grade(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(t.Context(), append([]string{"-root", "testdata"}, args...), &stdout, &stderr)
	if stderr.Len() > 0 {
		t.Logf("stderr: %s", stderr.String())
	}
	return code, stdout.String()
}

// wantLines checks that each want appears as a line of got, ignoring how the
// line is padded. A want ending in "..." matches the start of a line.
func wantLines(t *testing.T, got string, want ...string) {
	t.Helper()
	var lines []string
	for line := range strings.Lines(got) {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	for _, w := range want {
		if !slices.ContainsFunc(lines, func(line string) bool {
			prefix, ok := strings.CutSuffix(w, "...")
			return line == w || ok && strings.HasPrefix(line, prefix)
		}) {
			t.Errorf("no line %q in:\n%s", w, got)
		}
	}
}

func TestCleanUnit(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "clean")
	if code != 0 {
		t.Errorf("exit code %d; want 0", code)
	}
	wantLines(t, out,
		"ok solution",
		"ok mutant subtracts killed by TestAdd",
		"ok mutant off-by-one killed by TestAdd",
		"ok mutant hangs killed by TestAdd (timed out)",
		"ok mutant crashes killed by TestAdd",
		"ok mutant races killed by TestAdd (data race)",
		"grade: 1 units, 0 failing solutions, 5 mutants, 5 killed, 0 survivors, 0 spec errors",
	)
}

func TestSurvivor(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "survivor")
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"ok solution",
		"FAIL mutant always-five SURVIVED: ignores its arguments",
		"grade: 1 units, 0 failing solutions, 1 mutants, 0 killed, 1 survivors, 0 spec errors",
	)
}

func TestStaleMutant(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "stale")
	if code != 2 {
		t.Errorf("exit code %d; want 2", code)
	}
	wantLines(t, out,
		"SPEC mutant gone cannot be graded",
		`"old" occurs 0 times in solutions/add.go; want exactly 1`,
		`"old" occurs 2 times in solutions/add.go; want exactly 1`,
		"grade: 1 units, 0 failing solutions, 2 mutants, 0 killed, 0 survivors, 2 spec errors",
	)
}

func TestMutantThatDoesNotCompileIsNotAKill(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "nocompile")
	if code != 2 {
		t.Errorf("exit code %d; want 2", code)
	}
	wantLines(t, out,
		"SPEC mutant typo cannot be graded",
		"does not compile:",
		"grade: 1 units, 0 failing solutions, 1 mutants, 0 killed, 0 survivors, 1 spec errors",
	)
}

func TestFailingSolutionSkipsMutants(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "badsolution")
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"FAIL solution fails TestAdd",
		"add_test.go:7: Add(2, 3) = 6; want 5",
		"-- 1 mutants skipped",
	)
}

func TestSolutionsFlagSkipsMutants(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "survivor", "-solutions", "-count", "5")
	if code != 0 {
		t.Errorf("exit code %d; want 0", code)
	}
	wantLines(t, out, "grade: 1 units, 0 failing solutions, 0 mutants, 0 killed, 0 survivors, 0 spec errors")
}

func TestMineReportsEveryTest(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-mine", "mine")
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"TODO TestMul implement Mul",
		"FAIL TestSub",
		"add_test.go:13: Sub(5, 3) = -2; want 2",
		"PASS TestAdd",
		"1 of 3 tests pass",
	)
}

func TestUnknownUnit(t *testing.T) {
	t.Parallel()
	for _, flag := range []string{"-unit", "-mine"} {
		if code, _ := grade(t, flag, "nope"); code != 2 {
			t.Errorf("%s nope: exit code %d; want 2", flag, code)
		}
	}
}

func TestNoUnitsIsAnError(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	if code := run(t.Context(), []string{"-root", t.TempDir()}, &out, &out); code != 2 {
		t.Errorf("exit code %d; want 2:\n%s", code, out.String())
	}
}

func TestUnitNames(t *testing.T) {
	u := &Unit{Name: "07-concurrency-patterns-sync-package"}
	for query, want := range map[string]bool{
		"07":                                   true,
		"07-concurrency":                       true,
		"07-concurrency-patterns-sync-package": true,
		"0":                                    false,
		"7":                                    false,
		"sync":                                 false,
	} {
		if got := u.matches(query); got != want {
			t.Errorf("matches(%q) = %v; want %v", query, got, want)
		}
	}
}

func TestInvalidSpecs(t *testing.T) {
	const ok = `"package": ".", "replace": {"a.go": "b.go"}`
	for name, tt := range map[string]struct{ spec, want string }{
		"unknown field":  {`{` + ok + `, "mutant": []}`, `unknown field "mutant"`},
		"no package":     {`{"replace": {"a.go": "b.go"}}`, `"package" is missing`},
		"no replace":     {`{"package": "."}`, `"replace" is missing`},
		"missing file":   {`{"package": ".", "replace": {"a.go": "c.go"}}`, `c.go`},
		"bad timeout":    {`{` + ok + `, "timeout": "soon"}`, `"timeout" is "soon"`},
		"no why":         {`{` + ok + `, "mutants": [{"name": "m"}]}`, `mutant "m" has no "why"`},
		"duplicate name": {`{` + ok + `, "mutants": [{"name": "m", "why": "w"}, {"name": "m", "why": "w"}]}`, `defined twice`},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for file, data := range map[string]string{"a.go": "", "b.go": "", "grade.json": tt.spec} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, err := discover(dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("discover error = %v; want it to mention %q", err, tt.want)
			}
		})
	}
}
