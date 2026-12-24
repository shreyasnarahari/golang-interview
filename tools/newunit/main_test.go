package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A new unit must compile and be gradeable before anything is written.
func TestNewUnitCanBeGraded(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := create(root, "2-concurrency/new-unit"); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("go", "run", "../grade", "-root", root, "-min-mutants", "1").CombinedOutput(); err != nil {
		t.Errorf("grade: %v\n%s", err, out)
	}
	if err := create(root, "2-concurrency/new-unit"); err == nil || !strings.Contains(err.Error(), "exists already") {
		t.Errorf("creating it again: %v", err)
	}
}

func TestBadNames(t *testing.T) {
	for _, name := range []string{"", "lifetimes", "../x", "2-concurrency/Life", "2-concurrency/a/b"} {
		if err := create(t.TempDir(), name); err == nil {
			t.Errorf("create(%q) succeeded", name)
		}
	}
}
