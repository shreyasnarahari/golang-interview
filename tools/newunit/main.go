// Command newunit creates a unit from the template.
//
//	go run ./tools/newunit 2-concurrency/lifetimes
//
// The result is complete in form: it compiles, it can be graded, and everything
// that still has to be written says TODO.
package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"golang-interview/tools/internal/repo"
)

//go:embed template
var template embed.FS

var validName = regexp.MustCompile(`^[0-9]-[a-z]+/[a-z]+(-[a-z]+)*$`)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: newunit <level>/<name>, such as 2-concurrency/lifetimes")
		os.Exit(2)
	}
	root, err := repo.Root()
	if err == nil {
		err = create(root, os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "newunit:", err)
		os.Exit(1)
	}
	fmt.Printf("created %[1]s and grading/%[1]s; grade it with: go run ./tools/grade -unit %[1]s\n", os.Args[1])
}

// create writes the unit below root. The template has two trees: unit/ goes to
// the unit's directory, and grading/ to the same path below grading/.
func create(root, unit string) error {
	if !validName.MatchString(unit) {
		return fmt.Errorf("%q is not a name like 2-concurrency/lifetimes", unit)
	}
	targets := map[string]string{
		"unit":    filepath.Join(root, filepath.FromSlash(unit)),
		"grading": filepath.Join(root, "grading", filepath.FromSlash(unit)),
	}
	for _, dir := range targets {
		if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s exists already", dir)
		}
	}
	return fs.WalkDir(template, "template", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		tree, rest, _ := strings.Cut(strings.TrimPrefix(name, "template/"), "/")
		data, err := template.ReadFile(name)
		if err != nil {
			return err
		}
		// Go files carry a suffix, so that the template itself is not compiled.
		// The hidden check keeps it in the new unit, for the same reason.
		if tree == "unit" {
			rest = strings.TrimSuffix(rest, ".txt")
		}
		file := filepath.Join(targets[tree], filepath.FromSlash(rest))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		return os.WriteFile(file, []byte(strings.ReplaceAll(string(data), "UNIT", path.Base(unit))), 0o644)
	})
}
