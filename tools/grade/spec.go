package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Spec says how to grade one directory. The file grading/P.json is the spec for
// the directory P, and grading/P/ holds the files that only the grader needs.
// Specs are kept away from the exercises because they give away the answers.
type Spec struct {
	// Dir is the directory to grade, relative to P, if it is not P itself. With it, one
	// suite can be run against several solutions. All other paths are relative to Dir.
	Dir string `json:"dir"`
	// Package is the package under test, relative to P. The default is ".".
	Package string `json:"package"`
	// Replace maps each stub file to the solution file that is swapped in. Both
	// are relative to P. The stub may be a test file: see Pass. Two directories mean
	// all of the code in them: every Go file that is not a test comes from the
	// solution, and those that only the stub's directory has are hidden.
	Replace map[string]string `json:"replace"`
	// Count is how many times the suite runs. The default is 1.
	Count int `json:"count"`
	// Repeat is how many times that happens, each time in a new process and in a
	// new random order. The default is 1.
	Repeat int `json:"repeat"`
	// Timeout bounds Count runs of the suite. The default is 30s.
	Timeout string `json:"timeout"`
	// NoRace turns off the race detector, for suites that measure speed. It makes
	// code several times slower, and not all code by the same factor.
	NoRace bool `json:"noRace"`
	// Exclusive runs the suite while no other one is running, for measurements that
	// other work on the machine would spoil.
	Exclusive bool `json:"exclusive"`
	// Mutants are known-wrong implementations that the suite must reject.
	Mutants []Mutant `json:"mutants"`
	// Pass marks a unit in which the learner writes the tests and not the code.
	// It is how many mutants those tests must reject. If Replace names code as well,
	// that code is the learner's from an earlier unit. The mutants are then made from
	// the solution, and the learner's own code has to pass too.
	Pass int `json:"pass"`
	// Fix marks a unit in which the learner repairs a broken program. Together
	// with Pass, the broken program is a test suite, such as a flaky one.
	Fix *Fix `json:"fix"`
}

// Fix describes a broken program and how to recognise that it was repaired.
type Fix struct {
	// Original maps each broken file, relative to P, to a pristine copy in
	// grading/P. The learner edits the first, so the second is what "the
	// original" means.
	Original map[string]string `json:"original"`
	// Check is a hidden test file in grading/P. It fails on the original. A
	// broken test suite needs none, because it fails by itself.
	Check string `json:"check"`
	// Regression is the solution's own regression test, relative to P. It must
	// fail on the original too. When it is set, the learner has to write a
	// regression test and a DIAGNOSIS.md.
	Regression string `json:"regression"`
	// Report is a text that the learner has to write. With a Regression, the
	// default is the DIAGNOSIS.md that is described there.
	Report *Report `json:"report"`
}

// Report is a Markdown file that needs something under each of its headings.
type Report struct {
	File  string   `json:"file"`
	Parts []string `json:"parts"`
}

// Mutant is one known-wrong implementation. It is either an edit of one file
// (File, Old and New) or a whole file (Source).
type Mutant struct {
	Name string `json:"name"`
	// File is the solution file to change, or a file of the unit itself when the
	// unit's code is given. It may be omitted if there is one solution file.
	File string `json:"file,omitempty"`
	// Old must occur exactly once in File. New replaces it.
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`
	// Source is a complete replacement for File, in grading/P. Name it *.go.txt
	// so that the go tool does not compile it as part of a package.
	Source string `json:"source,omitempty"`
	// Why says what is wrong with the mutant.
	Why string `json:"why"`
}

// Unit is a directory with a spec.
type Unit struct {
	Name    string // slash-separated path of the directory, such as "debug/01-job-queue-stops"
	Dir     string // absolute path of the directory
	Support string // absolute path of the directory with the grader's own files
	Spec    Spec
	Timeout time.Duration
	hide    []string // files that must not be compiled with the solution, relative to Dir
}

// gradingDir holds the specs, below the root.
const gradingDir = "grading"

// keySuffix marks the answer keys of labs, which tools/lab reads.
const keySuffix = ".key.json"

// discover finds every spec below root/grading and returns the units in path
// order.
func discover(root string) ([]*Unit, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, gradingDir)
	var units []*Unit
	var errs []error
	err = filepath.WalkDir(base, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(file) != ".json" || strings.HasSuffix(file, keySuffix) {
			return nil
		}
		rel, err := filepath.Rel(base, strings.TrimSuffix(file, ".json"))
		if err != nil {
			return err
		}
		u := &Unit{
			Name:    filepath.ToSlash(rel),
			Dir:     filepath.Join(root, rel),
			Support: filepath.Join(base, rel),
		}
		if err := u.load(file); err != nil {
			errs = append(errs, fmt.Errorf("%s/%s.json: %w", gradingDir, u.Name, err))
			return nil
		}
		units = append(units, u)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return units, errors.Join(errs...)
}

func (u *Unit) load(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&u.Spec); err != nil {
		return err
	}
	return u.validate()
}

func (u *Unit) validate() error {
	s := &u.Spec
	u.Dir = u.path(s.Dir)
	if s.Package == "" {
		s.Package = "."
	}
	if len(s.Replace) == 0 {
		return errors.New(`"replace" is missing`)
	}
	exists := func(field, file string) error {
		if _, err := os.Stat(file); err != nil {
			return fmt.Errorf("%q: %w", field, err)
		}
		return nil
	}
	for stub, solution := range s.Replace {
		if err := errors.Join(exists("replace", u.path(stub)), exists("replace", u.path(solution))); err != nil {
			return err
		}
	}
	if err := u.expand(); err != nil {
		return err
	}
	if f := s.Fix; f != nil {
		if len(f.Original) == 0 || f.Check == "" && s.Pass == 0 {
			return errors.New(`"fix" needs "original" and "check"`)
		}
		if err := exists("check", u.support(f.Check)); err != nil {
			return err
		}
		if err := exists("regression", u.path(f.Regression)); err != nil {
			return err
		}
		for file, pristine := range f.Original {
			if _, ok := s.Replace[file]; !ok {
				return fmt.Errorf(`"original": %s has no entry in "replace"`, file)
			}
			if err := exists("original", u.support(pristine)); err != nil {
				return err
			}
		}
	}
	if s.Pass < 0 || s.Pass > len(s.Mutants) {
		return fmt.Errorf(`"pass" is %d, but there are %d mutants`, s.Pass, len(s.Mutants))
	}
	if s.Count < 0 {
		return fmt.Errorf(`"count" is %d`, s.Count)
	}
	if s.Repeat < 0 {
		return fmt.Errorf(`"repeat" is %d`, s.Repeat)
	}
	s.Count, s.Repeat = max(s.Count, 1), max(s.Repeat, 1)
	u.Timeout = 30 * time.Second
	if s.Timeout != "" {
		d, err := time.ParseDuration(s.Timeout)
		if err != nil || d <= 0 {
			return fmt.Errorf(`"timeout" is %q; want a positive duration`, s.Timeout)
		}
		u.Timeout = d
	}
	seen := make(map[string]bool)
	for i, m := range s.Mutants {
		switch {
		case m.Name == "":
			return fmt.Errorf("mutant %d has no name", i)
		case seen[m.Name]:
			return fmt.Errorf("mutant %q is defined twice", m.Name)
		case m.Why == "":
			return fmt.Errorf(`mutant %q has no "why"`, m.Name)
		}
		seen[m.Name] = true
	}
	return nil
}

// expand turns pairs of directories in Replace into pairs of files.
func (u *Unit) expand() error {
	files := make(map[string]string)
	for stub, solution := range u.Spec.Replace {
		if info, err := os.Stat(u.path(stub)); err != nil || !info.IsDir() {
			files[stub] = solution
			continue
		}
		theirs, err := u.code(solution)
		if err != nil {
			return err
		}
		if len(theirs) == 0 {
			return fmt.Errorf(`"replace": no Go code in %s`, solution)
		}
		for _, name := range theirs {
			files[path.Join(stub, name)] = path.Join(solution, name)
		}
		mine, err := u.code(stub)
		if err != nil {
			return err
		}
		for _, name := range mine {
			if !slices.Contains(theirs, name) {
				u.hide = append(u.hide, path.Join(stub, name))
			}
		}
	}
	u.Spec.Replace = files
	return nil
}

// code returns the names of the Go files in a directory that are not tests.
func (u *Unit) code(dir string) ([]string, error) {
	entries, err := os.ReadDir(u.path(dir))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func (u *Unit) path(rel string) string {
	return filepath.Join(u.Dir, filepath.FromSlash(rel))
}

func (u *Unit) support(rel string) string {
	return filepath.Join(u.Support, filepath.FromSlash(rel))
}

// An overlay maps files that the compiler wants to the files that it gets. An
// empty value hides a file. Both sides are absolute paths.
type overlay map[string]string

// solved swaps in the solution. In a unit with a broken program, the hidden
// check is the only test file.
func (u *Unit) solved() (overlay, error) {
	o := make(overlay)
	if u.Spec.Fix != nil {
		var err error
		if o, err = u.checked(); err != nil {
			return nil, err
		}
	}
	for _, file := range u.hide {
		o[u.path(file)] = ""
	}
	for stub, solution := range u.Spec.Replace {
		o[u.path(stub)] = u.path(solution)
	}
	return o, nil
}

// reference swaps in only the code of the solution, and leaves the learner's tests.
func (u *Unit) reference() overlay {
	o := make(overlay)
	for stub, solution := range u.Spec.Replace {
		if !strings.HasSuffix(stub, "_test.go") {
			o[u.path(stub)] = u.path(solution)
		}
	}
	if len(o) > 0 {
		for _, file := range u.hide {
			o[u.path(file)] = ""
		}
	}
	return o
}

// checked replaces every test file by the hidden check, if there is one.
func (u *Unit) checked() (overlay, error) {
	if u.Spec.Fix.Check == "" {
		return make(overlay), nil
	}
	return u.onlyTest(u.support(u.Spec.Fix.Check))
}

// onlyTest hides every test file of the package and adds one other.
func (u *Unit) onlyTest(file string) (overlay, error) {
	dir := u.path(u.Spec.Package)
	present, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil, err
	}
	o := make(overlay)
	for _, p := range present {
		o[p] = ""
	}
	o[filepath.Join(dir, "zz_grade_test.go")] = file
	return o, nil
}

// broken puts the original program back into o.
func (u *Unit) broken(o overlay) overlay {
	for file, pristine := range u.Spec.Fix.Original {
		o[u.path(file)] = u.support(pristine)
	}
	return o
}

// render returns the mutant's source and the file that it stands in for. An
// error means the spec is wrong, not that the mutant is.
func (u *Unit) render(m Mutant) (target string, src []byte, err error) {
	var targets, solutions []string
	for stub, solution := range u.Spec.Replace {
		solutions = append(solutions, solution)
		if m.File == solution || m.File == "" {
			targets = append(targets, stub)
		}
	}
	file := m.File
	switch {
	case len(targets) == 1:
		file = u.Spec.Replace[targets[0]]
	case len(targets) == 0 && filepath.IsLocal(filepath.FromSlash(m.File)):
		targets = []string{m.File} // the unit's own code, which has no stub
		if _, err := os.Stat(u.path(m.File)); err == nil {
			break
		}
		fallthrough
	default:
		slices.Sort(solutions)
		return "", nil, fmt.Errorf(`"file" is %q; want one of %q or a file of the unit`, m.File, solutions)
	}
	target = u.path(targets[0])

	if m.Source != "" {
		if m.Old != "" || m.New != "" {
			return "", nil, errors.New(`"source" cannot be combined with "old" and "new"`)
		}
		src, err = os.ReadFile(u.support(m.Source))
		return target, src, err
	}
	if m.Old == "" || m.Old == m.New {
		return "", nil, errors.New(`"old" must be set and differ from "new"`)
	}
	src, err = os.ReadFile(u.path(file))
	if err != nil {
		return "", nil, err
	}
	if n := strings.Count(string(src), m.Old); n != 1 {
		return "", nil, fmt.Errorf(`"old" occurs %d times in %s; want exactly 1`, n, file)
	}
	return target, []byte(strings.Replace(string(src), m.Old, m.New, 1)), nil
}
