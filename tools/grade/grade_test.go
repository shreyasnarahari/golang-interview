package main

import (
	"errors"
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

// Both suites of the fixture want to create the same directory and keep it for a moment.
func TestExclusiveSuitesDoNotOverlap(t *testing.T) {
	t.Setenv("GRADE_TEST_DIR", filepath.Join(t.TempDir(), "taken"))
	if code, out := grade(t, "-unit", "alone"); code != 0 {
		t.Errorf("exit code %d; want 0: the suites ran at the same time\n%s", code, out)
	}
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
		"-- 1 other checks skipped",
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
	for _, args := range [][]string{
		{"-unit", "nope"}, {"-mine", "nope"},
		{"-tests", "clean"}, // exists, but the learner writes no tests there
		{"-debug", "clean"}, // exists, but it is not a broken program
		{"-unit", "clean", "-mine", "clean"},
	} {
		if code, _ := grade(t, args...); code != 2 {
			t.Errorf("%q: exit code %d; want 2", args, code)
		}
	}
}

func TestBrokenProgram(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "unrepaired")
	if code != 0 {
		t.Errorf("exit code %d; want 0", code)
	}
	wantLines(t, out,
		"ok solution",
		"ok original fails TestHidden",
		"ok regression test passes on the solution, fails TestLastElementCounts on the original",
		"ok mutant still-wrong killed by TestHidden",
		"grade: 1 units, 0 failing solutions, 1 mutants, 1 killed, 0 survivors, 0 spec errors, 1 broken programs",
	)
}

func TestToothlessChecksAreReported(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-unit", "toothless")
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"FAIL original PASSES, so there is nothing to find",
		"FAIL regression test PASSES on the original, so it would not have caught the bug",
	)
}

func TestDebugAcceptsACompleteRepair(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-debug", "repaired")
	if code != 0 {
		t.Errorf("exit code %d; want 0:\n%s", code, out)
	}
	wantLines(t, out,
		"PASS TestHidden",
		"PASS accepts your fix",
		"PASS rejects the original: TestLastElementCounts",
		"PASS complete; compare it with the one in the solution directory",
	)
}

func TestDebugRejectsAnIncompleteRepair(t *testing.T) {
	t.Parallel()
	code, out := grade(t, "-mine", "unrepaired") // -mine picks the right mode
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"FAIL TestHidden",
		"PASS accepts your fix",
		"FAIL passes on the original, so it would not have caught the bug",
		`FAIL write something under: "## Root cause", "## Why this fix is enough"`,
	)
}

func TestDebugAsksForARegressionTest(t *testing.T) {
	t.Parallel()
	_, out := grade(t, "-debug", "toothless") // its directory has no test
	wantLines(t, out, "FAIL there is no test yet")
}

func TestTestsModeScoresTheLearnersTests(t *testing.T) {
	t.Parallel()
	if code, out := grade(t, "-unit", "tester"); code != 0 {
		t.Errorf("the reference tests: exit code %d; want 0:\n%s", code, out)
	}
	code, out := grade(t, "-tests", "tester")
	if code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out,
		"PASS your tests accept the correct code (1 runs)",
		"ok mutant 1 killed by TestMine",
		"FAIL mutant 2 SURVIVED",
		"1 of 2 mutants killed; 2 needed",
	)
	_, out = grade(t, "-tests", "tester", "-hints")
	wantLines(t, out, "FAIL mutant 2 SURVIVED: loses positive numbers")
}

// module writes the files into a new directory and returns it.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// A learner may split the code over other files than the solution does.
func TestWholeDirectories(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"go.mod":                 "module x\n",
		"lib/lib.go":             "package lib\n\nfunc Two() int { return two() }\n",
		"lib/mine.go":            "package lib\n\nfunc two() int { return 1 + 1 }\n",
		"lib/lib_test.go":        "package lib\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two() != 2 {\n\t\tt.Fail()\n\t}\n}\n",
		"solution/lib/lib.go":    "package lib\n\nfunc Two() int { return two() }\n",
		"solution/lib/theirs.go": "package lib\n\nfunc two() int { return 2 }\n",
		"proof/proof_test.go":    "package proof\n\nimport (\n\t\"testing\"\n\n\t\"x/lib\"\n)\n\nfunc TestProof(t *testing.T) {\n\tif lib.Two() != 2 {\n\t\tt.Fail()\n\t}\n}\n",
		"solution/proof_test.go": "package proof\n\nimport (\n\t\"testing\"\n\n\t\"x/lib\"\n)\n\nfunc TestProof(t *testing.T) {\n\tif lib.Two() != 2 {\n\t\tt.Fail()\n\t}\n}\n",
		"later/README":           "",
	}
	mutant := `"mutants": [{"name": "three", "file": "../solution/lib/theirs.go", "old": "2", "new": "3", "why": "one too many"}]`
	files["grading/lib.json"] = `{"replace": {".": "../solution/lib"}, ` + mutant + `}`
	files["grading/later.json"] = `{"dir": "../lib", "replace": {".": "../solution/lib"}, ` + mutant + `}`
	files["grading/proof.json"] = `{"pass": 1, "replace": {"proof_test.go": "../solution/proof_test.go", "../lib": "../solution/lib"}, ` + mutant + `}`
	root := module(t, files)

	var out strings.Builder
	if code := run(t.Context(), []string{"-root", root}, &out, &out); code != 0 {
		t.Errorf("exit code %d; want 0", code)
	}
	wantLines(t, out.String(),
		"ok mutant three killed by TestTwo", "ok mutant three killed by TestProof",
		"grade: 3 units, 0 failing solutions, 3 mutants, 3 killed, 0 survivors, 0 spec errors")

	out.Reset()
	if code := run(t.Context(), []string{"-root", root, "-mine", "proof"}, &out, &out); code != 0 {
		t.Errorf("exit code %d; want 0", code)
	}
	wantLines(t, out.String(), "ok mutant 1 killed by TestProof", "your tests on your own code:", "PASS TestProof")

	// Tests that catch every mutant say nothing about code that they reject.
	if err := os.WriteFile(filepath.Join(root, "lib", "mine.go"), []byte("package lib\n\nfunc two() int { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run(t.Context(), []string{"-root", root, "-mine", "proof"}, &out, &out); code != 1 {
		t.Errorf("exit code %d; want 1", code)
	}
	wantLines(t, out.String(), "1 of 1 mutants killed; 1 needed", "FAIL TestProof")
}

func TestMinMutants(t *testing.T) {
	t.Parallel()
	root := module(t, map[string]string{
		"go.mod":                      "module x\n",
		"1-x/unit/build/a.go":         "package a\n\nconst A = 1\n",
		"1-x/unit/build/b.txt":        "package a\n\nconst A = 2\n",
		"1-x/unit/build/a_test.go":    "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A != 2 {\n\t\tt.Fail()\n\t}\n}\n",
		"grading/1-x/unit/build.json": `{"replace": {"a.go": "b.txt"}}`,
	})
	for n, want := range map[string]int{"0": 0, "1": 1} {
		var out strings.Builder
		if code := run(t.Context(), []string{"-root", root, "-min-mutants", n}, &out, &out); code != want {
			t.Errorf("-min-mutants %s: exit code %d; want %d:\n%s", n, code, want, out.String())
		}
	}
}

// A query can match one part of a unit. The minimum is for the whole unit nevertheless.
func TestMinMutantsCountsThePartsThatAreNotGraded(t *testing.T) {
	t.Parallel()
	files := map[string]string{"go.mod": "module x\n"}
	for _, part := range []string{"build", "debug"} {
		dir := "1-x/unit/" + part
		files[dir+"/a.go"] = "package a\n\nconst A = 1\n"
		files[dir+"/b.txt"] = "package a\n\nconst A = 2\n"
		files[dir+"/a_test.go"] = "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif A != 2 {\n\t\tt.Fail()\n\t}\n}\n"
		files["grading/"+dir+".json"] = `{"replace": {"a.go": "b.txt"}, "mutants": [{"name": "three", "old": "2", "new": "3", "why": "one too many"}]}`
	}
	root := module(t, files)
	for n, want := range map[string]int{"2": 0, "3": 1} {
		var out strings.Builder
		if code := run(t.Context(), []string{"-root", root, "-unit", "debug", "-min-mutants", n}, &out, &out); code != want {
			t.Errorf("-min-mutants %s: exit code %d; want %d:\n%s", n, code, want, out.String())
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

func TestInvalidSpecs(t *testing.T) {
	const ok = `"package": ".", "replace": {"a.go": "b.go"}`
	for name, tt := range map[string]struct{ spec, want string }{
		"unknown field":  {`{` + ok + `, "mutant": []}`, `unknown field "mutant"`},
		"bad pass":       {`{` + ok + `, "pass": 1}`, `"pass" is 1, but there are 0 mutants`},
		"fix, no check":  {`{` + ok + `, "fix": {"original": {"a.go": "a.txt"}}}`, `"fix" needs "original" and "check"`},
		"no replace":     {`{"package": "."}`, `"replace" is missing`},
		"missing file":   {`{"package": ".", "replace": {"a.go": "c.go"}}`, `c.go`},
		"bad timeout":    {`{` + ok + `, "timeout": "soon"}`, `"timeout" is "soon"`},
		"no why":         {`{` + ok + `, "mutants": [{"name": "m"}]}`, `mutant "m" has no "why"`},
		"duplicate name": {`{` + ok + `, "mutants": [{"name": "m", "why": "w"}, {"name": "m", "why": "w"}]}`, `defined twice`},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := errors.Join(os.Mkdir(filepath.Join(dir, "u"), 0o755), os.Mkdir(filepath.Join(dir, "grading"), 0o755)); err != nil {
				t.Fatal(err)
			}
			for file, data := range map[string]string{"u/a.go": "", "u/b.go": "", "grading/u.json": tt.spec} {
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
