package proxy

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// write creates files below dir. Each entry is "name: content".
func write(t testing.TB, dir string, files map[string]string) string {
	t.Helper()
	for name, data := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(data), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func lib(t testing.TB, path, result string) string {
	t.Helper()
	return write(t, t.TempDir(), map[string]string{
		"go.mod": "module " + path + "\n\ngo 1.27\n",
		"lib.go": "package lib\n\nfunc Name() string { return \"" + result + "\" }\n",
	})
}

func publish(t testing.TB, dir, version, proxy string) {
	t.Helper()
	if err := Publish(dir, version, proxy); err != nil {
		t.Fatalf("Publish %s: %v", version, err)
	}
}

// environment is a machine that has never seen a module, and knows only one proxy.
type environment struct{ vars []string }

func newEnvironment(t testing.TB, proxy string) environment {
	t.Helper()
	cache := t.TempDir()
	return environment{append(os.Environ(),
		"GOPROXY=file://"+filepath.ToSlash(proxy), "GOMODCACHE="+cache, "GOSUMDB=off", "GONOPROXY=", "GOPRIVATE=",
		"GOFLAGS=-modcacherw", "GOWORK=off", "GOTOOLCHAIN=local")}
}

func (e environment) try(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env = dir, e.vars
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (e environment) run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	out, err := e.try(dir, args...)
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

func consumer(t testing.TB, imports string) string {
	t.Helper()
	return write(t, t.TempDir(), map[string]string{
		"go.mod":  "module example.com/consumer\n\ngo 1.27\n",
		"main.go": "package main\n\nimport lib \"" + imports + "\"\n\nfunc main() { println(lib.Name()) }\n",
	})
}

// Invariant 1, with capital letters, a prerelease and a second major version.
func TestTheGoCommandFindsIt(t *testing.T) {
	t.Parallel()
	proxy := t.TempDir()
	publish(t, lib(t, "example.com/Some/Lib", "one"), "v1.0.0", proxy)
	publish(t, lib(t, "example.com/Some/Lib", "ten"), "v1.10.0", proxy)
	publish(t, lib(t, "example.com/Some/Lib", "nine"), "v1.9.0", proxy)
	publish(t, lib(t, "example.com/Some/Lib", "candidate"), "v1.11.0-RC.1", proxy)
	publish(t, lib(t, "example.com/Some/Lib/v2", "two"), "v2.0.0", proxy)
	env := newEnvironment(t, proxy)
	for _, tt := range []struct{ path, version, want string }{
		{"example.com/Some/Lib", "latest", "ten"}, // the highest version that is not a prerelease
		{"example.com/Some/Lib", "v1.0.0", "one"},
		{"example.com/Some/Lib", "v1.11.0-RC.1", "candidate"},
		{"example.com/Some/Lib/v2", "latest", "two"},
	} {
		dir := consumer(t, tt.path)
		env.run(t, dir, "get", tt.path+"@"+tt.version)
		if got := env.run(t, dir, "run", "."); got != tt.want {
			t.Errorf("with %s@%s, the program prints %q; want %q", tt.path, tt.version, got, tt.want)
		}
	}
	if got := env.run(t, t.TempDir(), "list", "-m", "-versions", "example.com/Some/Lib"); got != "example.com/Some/Lib v1.0.0 v1.9.0 v1.10.0 v1.11.0-RC.1" {
		t.Errorf("the versions are %q", got)
	}
}

// tree returns the content of every file below dir.
func tree(t testing.TB, dir string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(name string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		files[name] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Invariant 2.
func TestAVersionNeverChanges(t *testing.T) {
	t.Parallel()
	proxy := t.TempDir()
	publish(t, lib(t, "example.com/lib", "old"), "v1.0.0", proxy)
	before := tree(t, proxy)
	for _, result := range []string{"old", "new"} {
		if err := Publish(lib(t, "example.com/lib", result), "v1.0.0", proxy); !errors.Is(err, ErrPublished) {
			t.Errorf("publishing v1.0.0 again: %v; want ErrPublished", err)
		}
	}
	after := tree(t, proxy)
	for name, data := range before {
		if after[name] != data {
			t.Errorf("%s has changed", filepath.Base(name))
		}
	}

	// Several at once: exactly one of them publishes, and what is there belongs to it.
	for range 20 {
		proxy := t.TempDir()
		var won atomic.Int64
		var winner atomic.Pointer[string]
		var wg sync.WaitGroup
		for i := range 8 {
			dir := t.TempDir()
			marker := strings.Repeat("x", 1000*(i+1))
			write(t, dir, map[string]string{"go.mod": "module example.com/lib\n", "mark": marker})
			wg.Go(func() {
				switch err := Publish(dir, "v1.0.0", proxy); {
				case err == nil:
					won.Add(1)
					winner.Store(&marker)
				case !errors.Is(err, ErrPublished):
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Fatalf("%d of 8 have published the same version", won.Load())
		}
		if got := inArchive(t, archives(t, proxy)[0], "example.com/lib@v1.0.0/mark"); got != *winner.Load() {
			t.Fatal("one has published the version, and the archive is from another")
		}
	}
}

// TestMain lets the test binary be a second process that publishes something.
func TestMain(m *testing.M) {
	dir := os.Getenv("PUBLISH_DIR")
	if dir == "" {
		m.Run()
		return
	}
	switch err := Publish(dir, "v1.0.0", os.Getenv("PUBLISH_PROXY")); {
	case errors.Is(err, ErrPublished):
		os.Exit(3)
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}
}

// Invariant 2 for two processes. The first one is stopped in the middle, when some of its files
// are there and the version is not visible yet. Then the second one publishes the same version.
// So it does not depend on luck whether they meet.
func TestTwoProcessesPublishTheSameVersion(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// With a large go.mod, it takes a moment to write the files.
	comment := strings.Repeat("// "+strings.Repeat("x", 97)+"\n", 20_000)
	first := write(t, t.TempDir(), map[string]string{"go.mod": "module example.com/lib\n" + comment, "mark": "first"})
	second := write(t, t.TempDir(), map[string]string{"go.mod": "module example.com/lib\n", "mark": "second"})
	for range 20 { // until the first one was stopped at the right moment
		proxy := t.TempDir()
		at := filepath.Join(proxy, "example.com", "lib", "@v")
		exists := func(suffix string) bool {
			_, err := os.Stat(filepath.Join(at, "v1.0.0"+suffix))
			return err == nil
		}
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "PUBLISH_DIR="+first, "PUBLISH_PROXY="+proxy)
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill() }) // also if it is stopped
		for end := time.Now().Add(20 * time.Second); !exists(".zip") && !exists(".mod") && !exists(".info"); {
			if time.Now().After(end) {
				t.Fatal("the other process does not publish anything")
			}
		}
		if err := cmd.Process.Signal(syscall.SIGSTOP); err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond) // the signal needs a moment
		caught := !exists(".info")
		result := make(chan error, 1)
		if caught {
			go func() { result <- Publish(second, "v1.0.0", proxy) }()
			time.Sleep(200 * time.Millisecond) // it waits for the first one, or it goes ahead
		}
		if err := cmd.Process.Signal(syscall.SIGCONT); err != nil {
			t.Fatal(err)
		}
		_ = cmd.Wait()
		if !caught {
			continue
		}
		var winners []string
		switch code := cmd.ProcessState.ExitCode(); code {
		case 0:
			winners = append(winners, "first")
		case 3: // ErrPublished
		default:
			t.Errorf("the first process ended with exit code %d", code)
		}
		if err := <-result; err == nil {
			winners = append(winners, "second")
		} else if !errors.Is(err, ErrPublished) {
			t.Errorf("the second one: %v; want nil or ErrPublished", err)
		}
		if len(winners) != 1 {
			t.Fatalf("those who have published the same version: %q; want exactly one", winners)
		}
		if got := inArchive(t, archives(t, proxy)[0], "example.com/lib@v1.0.0/mark"); got != winners[0] {
			t.Fatalf("the %s one has published the version, and the archive is from the %s", winners[0], got)
		}
		return
	}
	t.Log("the files and the version appear at the same moment, so there is nothing to interrupt")
}

// Invariant 3.
func TestVersions(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		path, version string
		ok            bool
	}{
		{"example.com/a", "v0.1.0", true}, {"example.com/a", "v1.2.3", true}, {"example.com/a", "v1.2.3-beta.1", true},
		{"example.com/a/v2", "v2.0.0", true}, {"example.com/a/v12", "v12.0.0", true}, {"example.com/v2/a", "v1.0.0", true},
		{"example.com/a", "v2.0.0", false}, {"example.com/a/v2", "v1.0.0", false}, {"example.com/a/v2", "v3.0.0", false},
		{"example.com/a", "1.0.0", false}, {"example.com/a", "v1.0", false}, {"example.com/a", "v1", false}, {"example.com/a", "v01.0.0", false},
		{"example.com/a", "latest", false}, {"example.com/a", "", false}, {"example.com/a", "v1.0.0/../../x", false},
		{"example.com/a", "v1.0.0+build", false},
	} {
		proxy := t.TempDir()
		err := Publish(lib(t, tt.path, "x"), tt.version, proxy)
		if tt.ok && err != nil || !tt.ok && !errors.Is(err, ErrVersion) {
			t.Errorf("%s as %q: %v; want ok = %t", tt.path, tt.version, err, tt.ok)
		}
		if !tt.ok && len(tree(t, proxy)) > 0 {
			t.Errorf("%s as %q was refused, and there are files in the proxy", tt.path, tt.version)
		}
	}
	if err := Publish(t.TempDir(), "v1.0.0", t.TempDir()); err == nil {
		t.Error("a directory without go.mod was published")
	}
}

// archives returns the zip files in a proxy.
func archives(t testing.TB, proxy string) (zips [][]byte) {
	t.Helper()
	for name, data := range tree(t, proxy) {
		if filepath.Ext(name) == ".zip" {
			zips = append(zips, []byte(data))
		}
	}
	return zips
}

// inArchive returns the content of one file.
func inArchive(t testing.TB, archive []byte, name string) string {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := r.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Invariants 4 and 5.
func TestArchive(t *testing.T) {
	t.Parallel()
	dir := write(t, t.TempDir(), map[string]string{
		"go.mod": "module example.com/lib // a comment\n\ngo 1.27\n", "a.go": "package lib\n", "sub/b.go": "package sub\n",
		"sub/data/x.txt": "data", "testdata/y": "y", "LICENSE": "free",
		"other/go.mod": "module example.com/other\n", "other/c.go": "package other\n", "other/deep/d.go": "package deep\n",
		"vendor/example.com/x/x.go": "package x\n", ".git/config": "secret",
	})
	if err := os.Symlink("/etc/hostname", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	first := t.TempDir()
	publish(t, dir, "v1.0.0", first)
	zips := archives(t, first)
	if len(zips) != 1 {
		t.Fatalf("there are %d zip files; want 1", len(zips))
	}
	r, err := zip.NewReader(bytes.NewReader(zips[0]), int64(len(zips[0])))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range r.File {
		names = append(names, strings.TrimPrefix(f.Name, "example.com/lib@v1.0.0/"))
	}
	if got := inArchive(t, zips[0], "example.com/lib@v1.0.0/sub/data/x.txt"); got != "data" {
		t.Errorf("x.txt has %q; want data", got)
	}
	slices.Sort(names)
	if want := []string{"LICENSE", "a.go", "go.mod", "sub/b.go", "sub/data/x.txt", "testdata/y"}; !slices.Equal(names, want) {
		t.Errorf("the archive has %q; want %q", names, want)
	}

	past := time.Now().Add(-1000 * time.Hour)
	if err := errors.Join(os.Chtimes(filepath.Join(dir, "a.go"), past, past), os.Chmod(filepath.Join(dir, "a.go"), 0o600)); err != nil {
		t.Fatal(err)
	}
	second := t.TempDir()
	publish(t, dir, "v1.0.0", second)
	if again := archives(t, second); len(again) != 1 || !bytes.Equal(again[0], zips[0]) {
		t.Error("the same files with another time and mode give another archive")
	}
}

// Invariant 6. One of the files cannot be written, because there is a directory in its place.
func TestAFailureLeavesNothingVisible(t *testing.T) {
	t.Parallel()
	for _, blocked := range []string{"v1.1.0.zip", "v1.1.0.mod"} {
		proxy := t.TempDir()
		at := filepath.Join(proxy, "example.com", "lib", "@v")
		publish(t, lib(t, "example.com/lib", "old"), "v1.0.0", proxy)
		write(t, at, map[string]string{blocked + "/x": ""})
		if err := Publish(lib(t, "example.com/lib", "new"), "v1.1.0", proxy); err == nil || errors.Is(err, ErrPublished) {
			t.Errorf("%s cannot be written: %v; want the error of the system", blocked, err)
		}
		_, err := os.Stat(filepath.Join(at, "v1.1.0.info"))
		if list, _ := os.ReadFile(filepath.Join(at, "list")); err == nil || strings.Contains(string(list), "v1.1.0") {
			t.Errorf("%s could not be written, and v1.1.0 is visible nevertheless", blocked)
		}
		if err := os.RemoveAll(filepath.Join(at, blocked)); err != nil {
			t.Fatal(err)
		}
		publish(t, lib(t, "example.com/lib", "new"), "v1.1.0", proxy) // the next attempt works
	}
}

// Invariant 6 again. While somebody publishes, others ask what is there, and get it.
func TestNobodySeesHalfAVersion(t *testing.T) {
	t.Parallel()
	proxy := t.TempDir()
	at := filepath.Join(proxy, "example.com", "lib", "@v")
	dir := lib(t, "example.com/lib", "x")
	write(t, dir, map[string]string{"big.txt": strings.Repeat("some text ", 200_000)})
	var done atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		for !done.Load() {
			list, _ := os.ReadFile(filepath.Join(at, "list"))
			infos, _ := filepath.Glob(filepath.Join(at, "v*.info"))
			seen := strings.Fields(string(list))
			for _, name := range infos {
				seen = append(seen, strings.TrimSuffix(filepath.Base(name), ".info"))
			}
			for _, v := range seen {
				if _, err := os.Stat(filepath.Join(at, v+".mod")); err != nil {
					t.Errorf("%s is visible without its go.mod: %v", v, err)
					return
				}
				z, err := zip.OpenReader(filepath.Join(at, v+".zip"))
				if err != nil {
					t.Errorf("%s is visible, and its archive is not complete: %v", v, err)
					return
				}
				_ = z.Close()
			}
		}
	})
	for _, v := range []string{"v1.0.0", "v1.1.0", "v1.2.0", "v1.3.0", "v1.4.0", "v1.5.0"} {
		publish(t, dir, v, proxy)
	}
	done.Store(true)
	wg.Wait()
}

// The release: see ../release/README.md. The directory has two modules, example.com/text and
// example.com/greet. Here they are published, and built on a machine that knows nothing.
func TestRelease(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(ReleaseDir, name))
		if err != nil {
			t.Fatalf("%v; see release/README.md", err)
		}
		return string(data)
	}
	textMod := read("text/go.mod")
	if _, err := os.Stat(filepath.Join(ReleaseDir, "greet", "text")); err == nil {
		t.Fatal("greet still has its own copy of text")
	}
	greetMod := read("greet/go.mod")
	if strings.Contains(greetMod, "replace") {
		t.Error("greet/go.mod has a replace directive, which works only on your machine")
	}

	proxy := t.TempDir()
	text := filepath.Join(ReleaseDir, "text")
	// Version 1.0.0 and the bad 1.1.0 are from before the retraction.
	old := write(t, t.TempDir(), map[string]string{
		"go.mod":  "module example.com/text\n\ngo 1.27\n",
		"text.go": "package text\n\nfunc Greeting(name string) string { return \"Hello, \" + name + \"!\" }\n",
	})
	publish(t, old, "v1.0.0", proxy)
	write(t, old, map[string]string{"text.go": "package text\n\nfunc Greeting(name string) string { return \"Hello, %!s(MISSING)!\" }\n"})
	publish(t, old, "v1.1.0", proxy)
	publish(t, text, "v1.1.1", proxy)
	publish(t, filepath.Join(ReleaseDir, "greet"), "v1.0.0", proxy)
	env := newEnvironment(t, proxy)

	// Nobody gets the bad version by accident, and whoever has it is told.
	if got := env.run(t, t.TempDir(), "list", "-m", "-versions", "example.com/text"); got != "example.com/text v1.0.0 v1.1.1" {
		t.Errorf("the versions of text are %q; want v1.0.0 and v1.1.1, because v1.1.0 is retracted", got)
	}
	user := consumer(t, "example.com/text")
	env.run(t, user, "get", "example.com/text@v1.1.0")
	if got := env.run(t, user, "list", "-m", "-u", "-f", "{{.Retracted}}", "example.com/text"); got == "" || got == "[]" {
		t.Errorf("somebody who uses v1.1.0 is not told that it is retracted, or not why: %q\n%s", got, textMod)
	}

	// The program is built from the proxy, with the exact versions and checksums that you
	// have committed.
	bin := t.TempDir()
	env.vars = append(env.vars, "GOBIN="+bin)
	env.run(t, t.TempDir(), "install", "example.com/greet@v1.0.0")
	out, err := exec.Command(filepath.Join(bin, "greet"), "Ann").CombinedOutput()
	if got := strings.TrimSpace(string(out)); got != "Hello, Ann!" || err != nil {
		t.Errorf("greet Ann prints %q, %v; want Hello, Ann!", got, err)
	}
	info := env.run(t, t.TempDir(), "version", "-m", filepath.Join(bin, "greet"))
	if !strings.Contains(info, "example.com/text\tv1.1.1") {
		t.Errorf("greet was built with another version of text; want v1.1.1:\n%s", info)
	}
}
