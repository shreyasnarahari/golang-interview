// Package proxy is the reference solution.
package proxy

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode"
)

// ErrPublished says that the version exists already.
var ErrPublished = errors.New("proxy: this version is published already")

// ErrVersion says that the version is not valid for the module.
var ErrVersion = errors.New("proxy: the version is not valid")

// ReleaseDir is the directory with the two modules that you release. The tests use it.
const ReleaseDir = "../solution/release"

// Publish makes the module in dir available as the given version in the directory proxy.
func Publish(dir, version, proxy string) error {
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return err
	}
	path, err := modulePath(mod)
	if err != nil {
		return err
	}
	if err := checkVersion(path, version); err != nil {
		return err
	}
	archive, err := pack(dir, path+"@"+version+"/")
	if err != nil {
		return err
	}
	info, err := json.Marshal(map[string]string{"Version": version})
	if err != nil {
		return err
	}
	at := filepath.Join(proxy, filepath.FromSlash(escape(path)), "@v")
	if err := os.MkdirAll(at, 0o755); err != nil {
		return err
	}
	// Two that publish the same version must not mix their files.
	unlock, err := lock(filepath.Join(at, ".lock"))
	if err != nil {
		return err
	}
	defer unlock()
	base := filepath.Join(at, escape(version))
	if _, err := os.Stat(base + ".info"); err == nil {
		return ErrPublished
	}
	// The go command finds a version by its .info file or in the list, so those come last. If
	// we do not get that far, the next attempt replaces what is there.
	for _, f := range []struct {
		suffix string
		data   []byte
	}{{".zip", archive}, {".mod", mod}, {".info", info}} {
		if err := replace(base+f.suffix, f.data); err != nil {
			return err
		}
	}
	return list(at)
}

// lock waits until nobody else has the lock. The system gives it back if the process ends.
func lock(name string) (unlock func(), err error) {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return func() { _ = f.Close() }, nil
}

var moduleLine = regexp.MustCompile(`(?m)^module[ \t]+"?([^\s"]+)"?`)

func modulePath(mod []byte) (string, error) {
	m := moduleLine.FindSubmatch(mod)
	if m == nil {
		return "", errors.New("proxy: go.mod has no module line")
	}
	return string(m[1]), nil
}

var (
	validVersion = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	majorSuffix  = regexp.MustCompile(`/v([2-9]|[1-9]\d+)$`)
)

// checkVersion applies the rule of import compatibility: v0 and v1 have no suffix in their
// path, and every later major version has its own.
func checkVersion(path, version string) error {
	v := validVersion.FindStringSubmatch(version)
	if v == nil {
		return fmt.Errorf("%w: %q is not like v1.2.3", ErrVersion, version)
	}
	want := v[1]
	if want == "0" {
		want = "1"
	}
	have := "1"
	if m := majorSuffix.FindStringSubmatch(path); m != nil {
		have = m[1]
	}
	if have != want {
		return fmt.Errorf("%w: %s does not fit the path %s", ErrVersion, version, path)
	}
	return nil
}

// escape replaces capital letters, because some file systems do not tell them apart.
func escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsUpper(r) {
			b.WriteByte('!')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// pack returns a zip with the files of the module in dir, each with prefix before its name.
func pack(dir, prefix string) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	// WalkDir goes in lexical order, so the order of the files is always the same. And the
	// headers have no times and no modes.
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name == dir {
				return nil
			}
			if d.Name() == "vendor" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			if _, err := os.Lstat(filepath.Join(name, "go.mod")); err == nil {
				return filepath.SkipDir // another module
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		f, err := w.CreateHeader(&zip.FileHeader{Name: prefix + filepath.ToSlash(rel), Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	})
	if err := errors.Join(err, w.Close()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// replace writes a file so that everybody sees the old one or all of the new one.
func replace(name string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(name), ".tmp-")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err := errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return os.Rename(f.Name(), name)
}

// list writes the list of versions again, from the files that are there. So a list that was
// never written, because a Publish was interrupted, is repaired by the next one.
func list(at string) error {
	infos, err := filepath.Glob(filepath.Join(at, "*.info"))
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, name := range infos {
		data, err := os.ReadFile(name) // the name of the file is escaped
		if err != nil {
			return err
		}
		var info struct{ Version string }
		if err := json.Unmarshal(data, &info); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		b.WriteString(info.Version + "\n")
	}
	return replace(filepath.Join(at, "list"), []byte(b.String()))
}
