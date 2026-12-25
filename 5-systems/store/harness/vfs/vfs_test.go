package vfs

import (
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
)

func TestOS(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	var sys OS
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	name := func(s string) string { return filepath.Join(dir, s) }
	must(sys.MkdirAll(dir))

	f, err := sys.Create(name("x"))
	must(err)
	_, err = io.WriteString(f, "hello world")
	must(err)
	must(errors.Join(f.Truncate(5), f.Sync(), f.Close()))
	if _, err := sys.Create(name("x")); !errors.Is(err, fs.ErrExist) {
		t.Errorf("Create of a name that exists: %v; want ErrExist", err)
	}
	f, err = sys.Append(name("x"))
	must(err)
	_, err = io.WriteString(f, "!")
	must(errors.Join(err, f.Close()))
	must(sys.Rename(name("x"), name("y")))
	must(sys.SyncDir(dir))
	f, err = sys.Open(name("y"))
	must(err)
	data, err := io.ReadAll(f)
	must(errors.Join(err, f.Close()))
	if string(data) != "hello!" {
		t.Errorf("the file has %q; want %q", data, "hello!")
	}
	if f, err := sys.Append(name("x")); !errors.Is(err, fs.ErrNotExist) || f != nil {
		t.Errorf("Append to a missing file = %v, %v; want nil, ErrNotExist", f, err)
	}

	lock, err := sys.Lock(name("LOCK"))
	must(err)
	if _, err := sys.Lock(name("LOCK")); !errors.Is(err, ErrLocked) {
		t.Errorf("the second Lock: %v; want ErrLocked", err)
	}
	must(lock.Close())
	lock, err = sys.Lock(name("LOCK"))
	must(err)
	must(lock.Close())

	names, err := sys.ReadDir(dir)
	must(err)
	if !slices.Equal(names, []string{"LOCK", "y"}) {
		t.Errorf("ReadDir = %q", names)
	}
	must(sys.Remove(name("y")))
}
