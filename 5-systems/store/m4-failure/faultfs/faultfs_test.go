package faultfs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"syscall"
	"testing"

	"golang-interview/5-systems/store/harness/vfs"
)

// seeds is how often a power loss is tried. Every outcome that is possible has to occur.
const seeds = 400

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fresh(t testing.TB, seed uint64) *FS {
	t.Helper()
	f := New(seed)
	must(t, f.MkdirAll("/d"))
	return f
}

func create(t testing.TB, f *FS, name, data string) vfs.File {
	t.Helper()
	h, err := f.Create(name)
	must(t, err)
	write(t, h, data)
	return h
}

func write(t testing.TB, h vfs.File, data string) {
	t.Helper()
	if n, err := io.WriteString(h, data); n != len(data) || err != nil {
		t.Fatalf("Write = %d, %v; want %d", n, err, len(data))
	}
}

// read returns the content of a file, or "missing".
func read(t testing.TB, f *FS, name string) string {
	t.Helper()
	h, err := f.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "missing"
	}
	must(t, err)
	b, err := io.ReadAll(h)
	must(t, errors.Join(err, h.Close()))
	return string(b)
}

// outcomes counts what script leaves behind with different seeds.
func outcomes(t *testing.T, script func(f *FS) string) map[string]int {
	t.Helper()
	seen := make(map[string]int)
	for seed := range uint64(seeds) {
		seen[script(fresh(t, seed))]++
	}
	return seen
}

// wantOnly checks that every wanted outcome occurs, and no other one.
func wantOnly(t *testing.T, what string, got map[string]int, want ...string) {
	t.Helper()
	for _, w := range want {
		if got[w] == 0 {
			t.Errorf("%s: %q never happens in %d power losses, and it could: %v", what, w, seeds, got)
		}
	}
	for g := range got {
		if !slices.Contains(want, g) {
			t.Errorf("%s: %q must not happen; want only %q", what, g, want)
		}
	}
}

func TestWithoutFailures(t *testing.T) {
	f := fresh(t, 1)
	h := create(t, f, "/d/a", "hello world")
	must(t, h.Truncate(5))
	write(t, h, "!")
	must(t, errors.Join(h.Sync(), h.Close()))
	if _, err := h.Write([]byte("x")); err == nil {
		t.Error("Write after Close returned no error")
	}
	if got := read(t, f, "/d/a"); got != "hello!" {
		t.Errorf("the file has %q; want %q", got, "hello!")
	}
	h, err := f.Append("/d/a")
	must(t, err)
	write(t, h, "?")
	must(t, f.Rename("/d/a", "/d/b"))
	if got := read(t, f, "/d/b"); got != "hello!?" {
		t.Errorf("the file has %q; want %q", got, "hello!?")
	}
	create(t, f, "/d/c", "new")
	must(t, f.Rename("/d/c", "/d/b"))
	if names, err := f.ReadDir("/d"); err != nil || !slices.Equal(names, []string{"b"}) || read(t, f, "/d/b") != "new" {
		t.Errorf("ReadDir = %q, %v, and b has %q; want only b, with the content of c", names, err, read(t, f, "/d/b"))
	}
	must(t, f.Change("/d/b", func(b []byte) []byte { return append(b, '+') }))
	if got := read(t, f, "/d/b"); got != "new+" {
		t.Errorf("after Change, the file has %q; want new+", got)
	}
	must(t, f.Remove("/d/b"))
	_, errOpen := f.Open("/d/b")
	_, errAppend := f.Append("/d/b")
	for what, err := range map[string]error{
		"Open": errOpen, "Append": errAppend, "Remove": f.Remove("/d/b"), "Rename": f.Rename("/d/b", "/d/x"),
	} {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s of a missing file: %v; want ErrNotExist", what, err)
		}
	}
	create(t, f, "/d/b", "")
	if _, err := f.Create("/d/b"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("Create of an existing file: %v; want ErrExist", err)
	}
}

// Invariant 1.
func TestPowerLossAndContent(t *testing.T) {
	lost := func(before func(t testing.TB, h vfs.File)) map[string]int {
		return outcomes(t, func(f *FS) string {
			h := create(t, f, "/d/a", "")
			must(t, f.SyncDir("/d"))
			before(t, h)
			f.PowerLoss()
			return read(t, f, "/d/a")
		})
	}
	wantOnly(t, "synced", lost(func(t testing.TB, h vfs.File) {
		write(t, h, "abc")
		must(t, h.Sync())
	}), "abc")
	wantOnly(t, "synced, and then two bytes", lost(func(t testing.TB, h vfs.File) {
		write(t, h, "abc")
		must(t, h.Sync())
		write(t, h, "de")
	}), "abc", "abcd", "abcde", "abc\x00e", "abcd\x00", "abc\x00\x00")
	wantOnly(t, "synced, and then shorter", lost(func(t testing.TB, h vfs.File) {
		write(t, h, "abc")
		must(t, h.Sync())
		must(t, h.Truncate(1))
	}), "abc", "a")
	// What is left after one power loss is on the disk, and stays.
	for seed := range uint64(50) {
		f := fresh(t, seed)
		create(t, f, "/d/a", "abcdef")
		must(t, f.SyncDir("/d"))
		f.PowerLoss()
		first := read(t, f, "/d/a")
		f.PowerLoss()
		if second := read(t, f, "/d/a"); second != first {
			t.Fatalf("seed %d: %q after one power loss and %q after another, without a write in between", seed, first, second)
		}
	}
}

// Invariant 2.
func TestPowerLossAndNames(t *testing.T) {
	list := func(f *FS) string {
		f.PowerLoss()
		names, err := f.ReadDir("/d")
		must(t, err)
		s := ""
		for _, name := range names {
			s += name + "=" + read(t, f, "/d/"+name) + " "
		}
		return strings.TrimSpace(s)
	}
	synced := func(f *FS, names ...string) {
		for _, name := range names {
			must(t, create(t, f, "/d/"+name, strings.ToUpper(name)).Sync())
		}
		must(t, f.SyncDir("/d"))
	}
	wantOnly(t, "two new files, both synced", outcomes(t, func(f *FS) string {
		must(t, create(t, f, "/d/a", "A").Sync())
		must(t, create(t, f, "/d/b", "B").Sync())
		return list(f)
	}), "", "a=A", "b=B", "a=A b=B")
	wantOnly(t, "with SyncDir", outcomes(t, func(f *FS) string { synced(f, "a", "b"); return list(f) }), "a=A b=B")
	wantOnly(t, "a renamed file", outcomes(t, func(f *FS) string {
		synced(f, "a", "b")
		must(t, f.Rename("/d/a", "/d/b"))
		return list(f)
	}), "a=A b=B", "b=A")
	wantOnly(t, "a renamed and a removed file", outcomes(t, func(f *FS) string {
		synced(f, "a", "x")
		must(t, f.Rename("/d/a", "/d/b"))
		must(t, f.Remove("/d/x"))
		return list(f)
	}), "a=A x=X", "b=A x=X", "a=A", "b=A")
}

// Invariant 3. The second Sync succeeds, and that means nothing for the data before it.
func TestFailedSync(t *testing.T) {
	script := func(cut func(f *FS)) map[string]int {
		return outcomes(t, func(f *FS) string {
			h := create(t, f, "/d/a", "ab")
			must(t, errors.Join(h.Sync(), f.SyncDir("/d")))
			write(t, h, "cd")
			f.Fail(Sync, 1, syscall.EIO)
			if err := h.Sync(); !errors.Is(err, syscall.EIO) {
				t.Fatalf("Sync = %v; want EIO", err)
			}
			if got := read(t, f, "/d/a"); got != "abcd" {
				t.Fatalf("after a failed Sync, a reader sees %q; want abcd", got)
			}
			write(t, h, "ef")
			must(t, h.Sync())
			cut(f)
			return read(t, f, "/d/a")
		})
	}
	for got := range script((*FS).PowerLoss) {
		if !strings.HasPrefix(got, "ab") || strings.Contains(got, "cd") || !strings.HasSuffix(got, "ef") || len(got) != 6 {
			t.Errorf("after a failed Sync, a good one, and a power loss: %q; want ab, two bytes that are not cd, and ef", got)
		}
	}
	wantOnly(t, "a failed Sync and a killed process", script((*FS).Kill), "abcdef")

	repaired := outcomes(t, func(f *FS) string {
		must(t, create(t, f, "/d/a", "A").Sync())
		f.Fail(SyncDir, 1, syscall.EIO)
		if err := f.SyncDir("/d"); !errors.Is(err, syscall.EIO) {
			t.Fatalf("SyncDir = %v; want EIO", err)
		}
		must(t, f.SyncDir("/d"))
		f.PowerLoss()
		return read(t, f, "/d/a")
	})
	wantOnly(t, "SyncDir failed and was repeated", repaired, "A")
}

// Invariants 4 and 5.
func TestTheEndOfAProcess(t *testing.T) {
	for name, end := range map[string]func(*FS){"Kill": (*FS).Kill, "PowerLoss": (*FS).PowerLoss} {
		f := fresh(t, 1)
		h := create(t, f, "/d/a", "abc")
		lock, err := f.Lock("/d/LOCK")
		must(t, err)
		if _, err := f.Lock("/d/LOCK"); !errors.Is(err, vfs.ErrLocked) {
			t.Errorf("a second Lock: %v; want ErrLocked", err)
		}
		if name == "PowerLoss" {
			must(t, errors.Join(h.Sync(), f.SyncDir("/d")))
		}
		f.Fail(Any, 1, syscall.EIO) // meant for the process that ends
		end(f)
		if got := read(t, f, "/d/a"); got != "abc" {
			t.Errorf("after %s, the file has %q; want abc", name, got)
		}
		if _, err := h.Write([]byte("x")); err == nil {
			t.Errorf("a file from before %s can still be written", name)
		}
		if err := h.Sync(); err == nil {
			t.Errorf("a file from before %s can still be synced", name)
		}
		second, err := f.Lock("/d/LOCK")
		if err != nil {
			t.Fatalf("after %s, the lock of the dead process is still there: %v", name, err)
		}
		_ = lock.Close() // must not open the lock of the new process
		if _, err := f.Lock("/d/LOCK"); err == nil {
			t.Errorf("a dead process has given back a lock that is not its own")
		}
		must(t, second.Close())
		create(t, f, "/d/b", "")
	}
	// What a killed process has not synced is still not durable.
	wantOnly(t, "killed, then a power loss", outcomes(t, func(f *FS) string {
		create(t, f, "/d/a", "")
		must(t, f.SyncDir("/d"))
		h, err := f.Append("/d/a")
		must(t, err)
		write(t, h, "x")
		f.Kill()
		f.PowerLoss()
		return read(t, f, "/d/a")
	}), "", "x", "\x00")
}

func TestFaults(t *testing.T) {
	f := fresh(t, 1)
	h := create(t, f, "/d/a", "") // operations 1 and 2
	f.Fail(Write, 2, syscall.EIO)
	f.Fail(Any, 5, syscall.EINTR)
	write(t, h, "ab")                      // Any: 1
	must(t, h.Sync())                      // 2
	n, err := h.Write([]byte("cdefghijk")) // 3, and the second Write
	if !errors.Is(err, syscall.EIO) || n < 0 || n > 9 {
		t.Errorf("Write = %d, %v; want EIO", n, err)
	}
	if got := read(t, f, "/d/a"); got != "abcdefghijk"[:2+n] {
		t.Errorf("a Write that returned %d has left %q", n, got)
	}
	must(t, h.Sync()) // 4
	if err := f.Remove("/d/a"); !errors.Is(err, syscall.EINTR) || read(t, f, "/d/a") == "missing" {
		t.Errorf("Remove = %v, and the file is %q; want EINTR and no effect", err, read(t, f, "/d/a"))
	}
	must(t, f.Remove("/d/a"))
	if got := f.Ops(); got != 8 {
		t.Errorf("Ops() = %d; want 8: Create, 3 of Write, 2 of Sync, 2 of Remove", got)
	}

	// A failed Write can stop at every byte.
	short := make(map[int]bool)
	for seed := range uint64(100) {
		f := fresh(t, seed)
		h, err := f.Create("/d/a")
		must(t, err)
		f.Fail(Write, 1, syscall.EIO)
		n, _ := h.Write([]byte("abc"))
		short[n] = true
	}
	if !short[0] || !short[1] || !short[2] {
		t.Errorf("a failed Write of 3 bytes has written %v; every part has to occur", short)
	}
}

func TestSpace(t *testing.T) {
	f := fresh(t, 1)
	h := create(t, f, "/d/a", "")
	f.Space(5)
	write(t, h, "abc")
	if n, err := h.Write([]byte("def")); n != 2 || !errors.Is(err, syscall.ENOSPC) {
		t.Errorf("Write with 2 bytes left = %d, %v; want 2, ENOSPC", n, err)
	}
	if n, err := h.Write([]byte("g")); n != 0 || !errors.Is(err, syscall.ENOSPC) {
		t.Errorf("Write with nothing left = %d, %v; want 0, ENOSPC", n, err)
	}
	f.Space(-1)
	write(t, h, "xyz")
	if got := read(t, f, "/d/a"); got != "abcdexyz" {
		t.Errorf("the file has %q; want abcdexyz", got)
	}
}

// The operation at which the power fails has happened or not. Afterwards, nothing does.
func TestCut(t *testing.T) {
	for name, tt := range map[string]struct {
		op   func(f *FS, h vfs.File) error
		want []string // the content of a, and then the names
	}{
		"Write":  {func(_ *FS, h vfs.File) error { _, err := h.Write([]byte("c")); return err }, []string{"ab a", "abc a", "ab\x00 a"}},
		"Create": {func(f *FS, _ vfs.File) error { _, err := f.Create("/d/b"); return err }, []string{"ab a", "ab a,b"}},
		"Remove": {func(f *FS, _ vfs.File) error { return f.Remove("/d/a") }, []string{"ab a", "missing "}},
		"Rename": {func(f *FS, _ vfs.File) error { return f.Rename("/d/a", "/d/b") }, []string{"ab a", "missing b"}},
	} {
		wantOnly(t, name, outcomes(t, func(f *FS) string {
			h := create(t, f, "/d/a", "ab")
			must(t, errors.Join(h.Sync(), f.SyncDir("/d")))
			f.CutAt(1)
			if err := tt.op(f, h); !errors.Is(err, ErrPower) {
				t.Fatalf("%s during the power loss: %v; want ErrPower", name, err)
			}
			_, errCreate := f.Create("/d/z")
			_, errLock := f.Lock("/d/LOCK")
			for _, err := range []error{errCreate, errLock, h.Sync(), f.SyncDir("/d")} {
				if !errors.Is(err, ErrPower) {
					t.Fatalf("an operation without power: %v; want ErrPower", err)
				}
			}
			f.PowerLoss()
			names, err := f.ReadDir("/d")
			must(t, err)
			return read(t, f, "/d/a") + " " + strings.Join(names, ",")
		}), tt.want...)
	}
	f := fresh(t, 1)
	f.CutAt(3)
	h := create(t, f, "/d/a", "ab")
	if err := h.Sync(); !errors.Is(err, ErrPower) {
		t.Errorf("the third operation after CutAt(3): %v; want ErrPower", err)
	}
	f.PowerLoss()
	create(t, f, "/d/c", "works again")
}

// Invariant 6.
func TestSameSeedSameResult(t *testing.T) {
	run := func(seed uint64) string {
		f := fresh(t, seed)
		for i := range 8 {
			create(t, f, fmt.Sprintf("/d/%d", i), "some data")
		}
		f.PowerLoss()
		s := ""
		for i := range 8 {
			s += read(t, f, fmt.Sprintf("/d/%d", i)) + ","
		}
		return s
	}
	different := make(map[string]bool)
	for seed := range uint64(20) {
		first := run(seed)
		for range 5 {
			if again := run(seed); again != first {
				t.Fatalf("seed %d has left %q, and then %q", seed, first, again)
			}
		}
		different[first] = true
	}
	if len(different) < 10 {
		t.Errorf("20 seeds have only %d different results", len(different))
	}
}
