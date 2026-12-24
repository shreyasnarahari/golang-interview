package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fence = "```"

// checkDocs runs check on a directory with the given files.
func checkDocs(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	err := check(t.Context(), &out, root)
	return out.String(), err
}

func goProgram(body string) string {
	return fence + "go\npackage main\n\n" + body + "\n" + fence + "\n"
}

func TestGoodProgramsAndFragments(t *testing.T) {
	out, err := checkDocs(t, map[string]string{
		"a.md":      goProgram("func main() {}") + fence + "go\nx := 1\n" + fence + "\n" + fence + "sh\nfalse\n" + fence + "\n",
		"dir/b.md":  fence + "go\ntype T int\n" + fence + "\n",
		"plan/c.md": goProgram("func main() { not Go }"),
		".x/d.md":   goProgram("func main() { not Go }"),
	})
	if err != nil {
		t.Errorf("check: %v", err)
	}
	for _, want := range []string{"   1  a.md\n", "   1  " + filepath.Join("dir", "b.md") + "\n", "1 programs run, 0 failed, 2 fragments skipped, 0 broken links"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
}

func TestLinks(t *testing.T) {
	program := goProgram("func main() {}")
	out, err := checkDocs(t, map[string]string{
		"a.md":     program + "[b](dir/b.md#part), [dir](dir/), [`c`](dir/b.md), [web](https://example.com/x), [here](#top), `f[T](x)`\n" + fence + "\nm[k](v)\n" + fence + "\n",
		"dir/b.md": "[up](../a.md)\n",
	})
	if err != nil {
		t.Errorf("good links: %v\n%s", err, out)
	}
	out, err = checkDocs(t, map[string]string{"a.md": program + "[x](gone.md) and [`y`](dir/gone/)\n"})
	if err == nil || !strings.Contains(out, "FAIL a.md: the link to gone.md leads nowhere") || !strings.Contains(out, "the link to dir/gone/ leads") {
		t.Errorf("broken links: %v\n%s", err, out)
	}
}

func TestBadProgramsFail(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ body, want string }{
		"does not compile": {"func main() { undefined() }", "does not compile"},
		"panics":           {`func main() { panic("boom") }`, "panic: boom"},
		"data race":        {"func main() {\n\tn, done := 0, make(chan bool)\n\tgo func() { n++; done <- true }()\n\tn++\n\t<-done\n}", "DATA RACE"},
		"never ends":       {"func main() { for {} }", "still running after 10s"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, err := checkDocs(t, map[string]string{"a.md": "text\n\n" + goProgram(tt.body)})
			if err == nil {
				t.Error("check accepts the program")
			}
			if !strings.Contains(out, "FAIL a.md:3: ") || !strings.Contains(out, tt.want) {
				t.Errorf("no failure at line 3 that mentions %q in:\n%s", tt.want, out)
			}
		})
	}
}

func TestBadInputFails(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no program":     {"a.md": "only text\n"},
		"unclosed fence": {"a.md": goProgram("func main() {}") + fence + "go\nx := 1\n"},
	} {
		if _, err := checkDocs(t, files); err == nil {
			t.Errorf("%s: check returned no error", name)
		}
	}
	if err := check(t.Context(), &strings.Builder{}, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("a missing directory is not an error")
	}
}
