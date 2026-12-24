package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Spec is the content of a unit's grade.json. Every path is relative to the
// directory that holds the file.
type Spec struct {
	// Package is the package under test, such as "./exercises".
	Package string `json:"package"`
	// Replace maps each stub file to the solution file that is swapped in.
	Replace map[string]string `json:"replace"`
	// Count is how many times the suite runs. The default is 1.
	Count int `json:"count"`
	// Timeout bounds Count runs of the suite. The default is 30s.
	Timeout string `json:"timeout"`
	// Mutants are known-wrong implementations that the suite must reject.
	Mutants []Mutant `json:"mutants"`
}

// Mutant is one known-wrong implementation. It is either an edit of a solution
// file (File, Old and New) or a whole file (Source).
type Mutant struct {
	Name string `json:"name"`
	// File is the solution file to change. It may be omitted for a Source
	// mutant when the unit has only one solution file.
	File string `json:"file,omitempty"`
	// Old must occur exactly once in File. New replaces it.
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`
	// Source is a complete replacement for File. Name it *.go.txt so that the
	// go tool does not compile it as part of a package.
	Source string `json:"source,omitempty"`
	// Why says what is wrong with the mutant.
	Why string `json:"why"`
}

// Unit is a directory with a grade.json.
type Unit struct {
	Name    string // base name of the directory
	Dir     string // absolute path
	Spec    Spec
	Timeout time.Duration
}

// discover finds every unit below root and returns them in path order. It
// looks at nothing but grade.json, so units can move freely.
func discover(root string) ([]*Unit, error) {
	var units []*Unit
	var errs []error
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			hidden := strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata"
			if path != root && hidden {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "grade.json" {
			return nil
		}
		u, err := loadUnit(path)
		if err != nil {
			errs = append(errs, err)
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

func loadUnit(path string) (*Unit, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	u := &Unit{Dir: filepath.Dir(abs)}
	u.Name = filepath.Base(u.Dir)
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&u.Spec); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := u.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return u, nil
}

func (u *Unit) validate() error {
	s := &u.Spec
	if s.Package == "" {
		return errors.New(`"package" is missing`)
	}
	if len(s.Replace) == 0 {
		return errors.New(`"replace" is missing`)
	}
	for stub, solution := range s.Replace {
		for _, p := range []string{stub, solution} {
			if _, err := os.Stat(u.path(p)); err != nil {
				return fmt.Errorf(`"replace": %w`, err)
			}
		}
	}
	if s.Count < 0 {
		return fmt.Errorf(`"count" is %d`, s.Count)
	}
	s.Count = max(s.Count, 1)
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

func (u *Unit) path(rel string) string {
	return filepath.Join(u.Dir, filepath.FromSlash(rel))
}

// matches reports whether query names the unit: "07" and
// "07-concurrency-patterns-sync-package" both name module 07.
func (u *Unit) matches(query string) bool {
	return u.Name == query || strings.HasPrefix(u.Name, query+"-")
}

// overlay returns the stub-to-solution replacements with absolute paths.
func (u *Unit) overlay() map[string]string {
	abs := make(map[string]string, len(u.Spec.Replace))
	for stub, solution := range u.Spec.Replace {
		abs[u.path(stub)] = u.path(solution)
	}
	return abs
}

// render returns the mutant's source and the stub file it stands in for. An
// error means the spec is wrong, not that the mutant is.
func (u *Unit) render(m Mutant) (stub string, src []byte, err error) {
	stubs := make([]string, 0, 1)
	for stub, solution := range u.Spec.Replace {
		if m.File == solution || m.File == "" && m.Source != "" {
			stubs = append(stubs, stub)
		}
	}
	if len(stubs) != 1 {
		solutions := make([]string, 0, len(u.Spec.Replace))
		for _, s := range u.Spec.Replace {
			solutions = append(solutions, s)
		}
		slices.Sort(solutions)
		return "", nil, fmt.Errorf(`"file" is %q; want one of %q`, m.File, solutions)
	}
	stub = u.path(stubs[0])

	if m.Source != "" {
		if m.Old != "" || m.New != "" {
			return "", nil, errors.New(`"source" cannot be combined with "old" and "new"`)
		}
		src, err = os.ReadFile(u.path(m.Source))
		return stub, src, err
	}

	if m.Old == "" || m.Old == m.New {
		return "", nil, errors.New(`"old" must be set and differ from "new"`)
	}
	src, err = os.ReadFile(u.path(m.File))
	if err != nil {
		return "", nil, err
	}
	if n := strings.Count(string(src), m.Old); n != 1 {
		return "", nil, fmt.Errorf(`"old" occurs %d times in %s; want exactly 1`, n, m.File)
	}
	return stub, []byte(strings.Replace(string(src), m.Old, m.New, 1)), nil
}
