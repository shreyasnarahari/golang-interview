// Command measure publishes small modules into a directory, and asks the go command.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	proxy "golang-interview/4-engineering/modules/solution/build"
)

// world is a proxy with modules, and a machine that knows no other one.
type world struct {
	root string
	env  []string
}

func main() {
	root, err := os.MkdirTemp("", "quiz-")
	if err == nil {
		defer func() { _ = os.RemoveAll(root) }()
		var answers map[string]string
		w := &world{root: root, env: append(os.Environ(),
			"GOPROXY=file://"+filepath.ToSlash(root)+"/proxy", "GOMODCACHE="+root+"/cache", "GOSUMDB=off",
			"GONOPROXY=", "GOPRIVATE=", "GOFLAGS=-modcacherw", "GOWORK=", "GOTOOLCHAIN=local")}
		if answers, err = w.ask(); err == nil {
			err = json.NewEncoder(os.Stdout).Encode(answers)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

// files writes files below a new directory.
func (w *world) files(name string, files map[string]string) (string, error) {
	dir := filepath.Join(w.root, name)
	for file, data := range files {
		file = filepath.Join(dir, filepath.FromSlash(file))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(data), 0o644)); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// run runs a command in dir and returns what it prints.
func (w *world) run(dir string, args ...string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir, cmd.Env = dir, w.env
	if name, value, ok := strings.Cut(args[0], "="); ok { // a variable first, as in a shell
		cmd = exec.Command(args[1], args[2:]...)
		cmd.Dir, cmd.Env = dir, append(w.env[:len(w.env):len(w.env)], name+"="+value)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("%s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), err
}

const goLine = "\n\ngo 1.27\n\n"

func (w *world) publishAll() error {
	type module struct{ path, version, mod string }
	modules := []module{
		{"x.test/c", "v1.2.0", ""}, {"x.test/c", "v1.3.0", ""}, {"x.test/c", "v1.4.0", ""},
		{"x.test/c", "v1.5.0", "retract v1.5.0 // broken\n"}, {"x.test/c/v2", "v2.0.0", ""},
		{"x.test/a", "v1.0.0", "require x.test/c v1.3.0\n"},    // for the simple questions
		{"x.test/b", "v1.0.0", "require x.test/c v1.4.0\n"},    //
		{"x.test/olda", "v1.1.0", "require x.test/c v1.4.0\n"}, // needs C
		{"x.test/olda", "v1.2.0", ""},                          // does not need it any more
		{"x.test/user", "v1.0.0", "require (\n\tx.test/olda v1.1.0\n\tx.test/c v1.4.0 // indirect\n)\n"},
		{"x.test/replacer", "v1.0.0", "require x.test/c v1.3.0\n\nreplace x.test/c => ../nowhere\n"},
	}
	for i, m := range modules {
		code := "package lib\n\nconst Version = \"" + m.version + "\"\n"
		dir, err := w.files(fmt.Sprint("src/", i), map[string]string{"go.mod": "module " + m.path + goLine + m.mod, "lib.go": code})
		if err != nil {
			return err
		}
		if err := proxy.Publish(dir, m.version, filepath.Join(w.root, "proxy")); err != nil {
			return err
		}
	}
	return nil
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func (w *world) ask() (map[string]string, error) {
	if err := w.publishAll(); err != nil {
		return nil, err
	}
	questions := map[string]func(dir string) (string, error){
		"diamond":          w.versionOfC("require (\n\tx.test/a v1.0.0\n\tx.test/b v1.0.0\n)\n"),
		"direct-lower":     w.versionOfC("require (\n\tx.test/a v1.0.0\n\tx.test/c v1.2.0\n)\n"),
		"needed-by-nobody": w.versionOfC("require (\n\tx.test/olda v1.2.0\n\tx.test/user v1.0.0\n)\n"),
		"excluded":         w.versionOfC("require (\n\tx.test/a v1.0.0\n\tx.test/b v1.0.0\n)\n\nexclude x.test/c v1.4.0\n"),
		"replace-below":    w.replaceBelow,
		"retracted":        w.retracted,
		"two-majors":       w.twoMajors,
		"workspace":        w.workspace("GOWORK=off"),
		"workspace-on":     w.workspace("GOWORK="),
		"vendor-change":    w.vendorChange,
		"missing-sum":      w.missingSum,
		"trimpath":         w.sameFile(),
		"trimpath-on":      w.sameFile("-trimpath"),
		"embed-hidden":     w.embed("static"),
		"embed-star":       w.embed("static/*"),
		"file-name":        w.fileName,
	}
	answers := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	slots := make(chan struct{}, max(2, runtime.NumCPU()/2))
	for id, question := range questions {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			answer, err := question("q/" + id)
			mu.Lock()
			defer mu.Unlock()
			answers[id] = answer
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", id, err))
			}
		})
	}
	wg.Wait()
	return answers, errors.Join(errs...)
}

const (
	mainMod = "module x.test/main" + goLine
	useC    = "package main\n\nimport lib \"x.test/c\"\n\nfunc main() { println(lib.Version) }\n"
)

// versionOfC returns the version of C that a module with these requirements gets.
func (w *world) versionOfC(requirements string) func(string) (string, error) {
	return func(name string) (string, error) {
		dir, err := w.files(name, map[string]string{"go.mod": mainMod + requirements})
		if err != nil {
			return "", err
		}
		out, err := w.run(dir, "go", "list", "-mod=mod", "-m", "all")
		if m := regexp.MustCompile(`(?m)^x\.test/c (\S+)`).FindStringSubmatch(out); m != nil {
			return m[1], err
		}
		return "none", err
	}
}

func (w *world) replaceBelow(name string) (string, error) {
	dir, err := w.files(name, map[string]string{"go.mod": mainMod + "require x.test/replacer v1.0.0\n"})
	if err != nil {
		return "", err
	}
	out, err := w.run(dir, "go", "list", "-mod=mod", "-m", "-f", "{{.Version}} {{.Replace}}", "x.test/c")
	return yes(out != "v1.3.0 <nil>"), err
}

func (w *world) retracted(name string) (string, error) {
	dir, err := w.files(name, map[string]string{"go.mod": mainMod, "main.go": useC})
	if err != nil {
		return "", err
	}
	if _, err := w.run(dir, "go", "get", "x.test/c@latest"); err != nil {
		return "", err
	}
	return w.run(dir, "go", "list", "-m", "-f", "{{.Version}}", "x.test/c")
}

func (w *world) twoMajors(name string) (string, error) {
	dir, err := w.files(name, map[string]string{
		"go.mod":  mainMod,
		"main.go": "package main\n\nimport (\n\tone \"x.test/c\"\n\ttwo \"x.test/c/v2\"\n)\n\nfunc main() { println(one.Version, two.Version) }\n",
	})
	if err != nil {
		return "", err
	}
	if _, err := w.run(dir, "go", "get", "x.test/c@v1.5.0", "x.test/c/v2@v2.0.0"); err != nil {
		return "", err
	}
	out, err := w.run(dir, "go", "run", ".")
	return yes(out == "v1.5.0 v2.0.0"), err
}

func (w *world) workspace(variable string) func(string) (string, error) {
	return func(name string) (string, error) {
		dir, err := w.files(name, map[string]string{
			"go.work": "go 1.27\n\nuse (\n\t./main\n\t./c\n)\n", "main/go.mod": mainMod, "main/main.go": useC,
			"c/go.mod": "module x.test/c" + goLine, "c/lib.go": "package lib\n\nconst Version = \"changed\"\n",
		})
		if err != nil {
			return "", err
		}
		main := filepath.Join(dir, "main")
		if _, err := w.run(main, "GOWORK=off", "go", "get", "x.test/c@v1.4.0"); err != nil {
			return "", err
		}
		out, err := w.run(main, variable, "go", "run", ".")
		return yes(out == "changed"), err
	}
}

func (w *world) vendorChange(name string) (string, error) {
	dir, err := w.files(name, map[string]string{"go.mod": mainMod, "main.go": useC})
	if err != nil {
		return "", err
	}
	for _, args := range [][]string{{"go", "get", "x.test/c@v1.4.0"}, {"go", "mod", "vendor"}} {
		if _, err := w.run(dir, args...); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "vendor/x.test/c/lib.go"), []byte("package lib\n\nconst Version = \"by hand\"\n"), 0o644); err != nil {
		return "", err
	}
	out, err := w.run(dir, "go", "run", ".")
	return yes(err != nil || out != "by hand"), nil
}

func (w *world) missingSum(name string) (string, error) {
	dir, err := w.files(name, map[string]string{"go.mod": mainMod, "main.go": useC})
	if err != nil {
		return "", err
	}
	if _, err := w.run(dir, "go", "get", "x.test/c@v1.4.0"); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), nil, 0o644); err != nil {
		return "", err
	}
	_, err = w.run(dir, "go", "build", "-o", os.DevNull, ".")
	return yes(err == nil), nil
}

func (w *world) sameFile(flags ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		var bins [2][]byte
		for i := range bins {
			dir, err := w.files(fmt.Sprint(name, "/place", i), map[string]string{"go.mod": mainMod, "main.go": "package main\n\nfunc main() { println(1) }\n"})
			if err != nil {
				return "", err
			}
			if _, err := w.run(dir, append([]string{"go", "build", "-o", "out"}, append(flags, ".")...)...); err != nil {
				return "", err
			}
			if bins[i], err = os.ReadFile(filepath.Join(dir, "out")); err != nil {
				return "", err
			}
		}
		return yes(bytes.Equal(bins[0], bins[1])), nil
	}
}

func (w *world) embed(pattern string) func(string) (string, error) {
	return func(name string) (string, error) {
		dir, err := w.files(name, map[string]string{
			"go.mod": mainMod, "static/a.txt": "a", "static/.hidden": "h",
			"main.go": "package main\n\nimport \"embed\"\n\n//go:embed " + pattern + "\nvar files embed.FS\n\nfunc main() {\n\t_, err := files.ReadFile(\"static/.hidden\")\n\tprintln(err == nil)\n}\n",
		})
		if err != nil {
			return "", err
		}
		out, err := w.run(dir, "go", "run", ".")
		return yes(out == "true"), err
	}
}

func (w *world) fileName(name string) (string, error) {
	dir, err := w.files(name, map[string]string{"go.mod": mainMod, "main.go": "package main\n\nfunc main() {}\n", "parse_js.go": "package main\n"})
	if err != nil {
		return "", err
	}
	out, err := w.run(dir, "GOOS=linux", "go", "list", "-f", "{{.GoFiles}}", ".")
	return yes(strings.Contains(out, "parse_js.go")), err
}
