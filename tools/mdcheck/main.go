// Command mdcheck runs the Go programs embedded in the repository's Markdown, and checks
// the links between its files.
//
//	go run ./tools/mdcheck [directory]
//
// It extracts every ```go block and keeps the complete programs, meaning those
// with "package main" and "func main(". Each one must compile, and must finish
// without an error or a data race within 10 seconds. This shows that a program
// runs, not that it does what the text around it says.
//
// A relative link must name a file or directory that exists. Links to other sites are not
// checked, because that would make the result depend on the network.
//
// Fragments, such as single declarations, cannot be checked. They are counted
// per file, so that it stays visible how much is unchecked. The directory plan/
// is skipped, because it holds code that has not been written yet.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const runTimeout = 10 * time.Second

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	if err := check(context.Background(), os.Stdout, root); err != nil {
		fmt.Fprintln(os.Stderr, "mdcheck:", err)
		os.Exit(1)
	}
}

// program is a complete program found in a Markdown file.
type program struct {
	file string // relative to the root
	line int    // of the opening fence
	src  string
	err  error
}

// check runs every program below root and reports to w. It returns an error if a
// program fails, a file cannot be read, or there is nothing to check.
func check(ctx context.Context, w io.Writer, root string) error {
	var programs []*program
	var fragments, broken []string
	skipped := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "plan" || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		for _, target := range links(string(data)) {
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), filepath.FromSlash(target))); err != nil {
				broken = append(broken, fmt.Sprintf("FAIL %s: the link to %s leads nowhere", name, target))
			}
		}
		blocks, err := goBlocks(string(data))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		n := 0
		for _, b := range blocks {
			if isComplete(b.src) {
				programs = append(programs, &program{file: name, line: b.line, src: b.src})
			} else {
				n++
			}
		}
		if n > 0 {
			skipped += n
			fragments = append(fragments, fmt.Sprintf("%4d  %s", n, name))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(programs) == 0 {
		return errors.New("no complete program found; has the Markdown format changed?")
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, max(1, min(4, runtime.NumCPU()/2)))
	for _, p := range programs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			p.err = run(ctx, p.src)
		})
	}
	wg.Wait()

	fmt.Fprintln(w, "Fragments that were not checked:")
	for _, line := range fragments {
		fmt.Fprintln(w, line)
	}
	for _, line := range broken {
		fmt.Fprintln(w, line)
	}
	failed := 0
	for _, p := range programs {
		if p.err != nil {
			failed++
			fmt.Fprintf(w, "FAIL %s:%d: %v\n", p.file, p.line, p.err)
		}
	}
	fmt.Fprintf(w, "mdcheck: %d programs run, %d failed, %d fragments skipped, %d broken links\n", len(programs), failed, skipped, len(broken))
	if failed+len(broken) > 0 {
		return fmt.Errorf("%d programs failed, %d links are broken", failed, len(broken))
	}
	return nil
}

var link = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// links returns the targets of the relative links in a Markdown document, without their
// fragments. Code is left out, because Go has the same syntax for a conversion.
func links(doc string) []string {
	var targets []string
	code := false
	for line := range strings.Lines(doc) {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			code = !code
			continue
		}
		if code {
			continue
		}
		for i, part := range strings.Split(line, "`") {
			if i%2 == 1 {
				line = strings.Replace(line, "`"+part+"`", "code", 1)
			}
		}
		for _, m := range link.FindAllStringSubmatch(line, -1) {
			target, _, _ := strings.Cut(m[1], "#")
			if target != "" && !strings.Contains(target, ":") {
				targets = append(targets, target)
			}
		}
	}
	return targets
}

type block struct {
	line int
	src  string
}

// goBlocks returns the ```go blocks of a Markdown document.
func goBlocks(doc string) ([]block, error) {
	var blocks []block
	var cur *block // the open Go block
	open := 0      // line of the fence that is open, Go or not
	for i, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case open == 0 && strings.HasPrefix(trimmed, "```"):
			open = i + 1
			if lang := strings.TrimPrefix(trimmed, "```"); lang == "go" || lang == "golang" {
				cur = &block{line: open}
			}
		case open != 0 && trimmed == "```":
			if cur != nil {
				blocks = append(blocks, *cur)
			}
			open, cur = 0, nil
		case cur != nil:
			cur.src += line + "\n"
		}
	}
	if open != 0 {
		return nil, fmt.Errorf("the code block at line %d is never closed", open)
	}
	return blocks, nil
}

func isComplete(src string) bool {
	return strings.Contains(src, "package main") && strings.Contains(src, "func main(")
}

// run builds src with the race detector and runs it.
func run(ctx context.Context, src string) error {
	dir, err := os.MkdirTemp("", "mdcheck-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file, bin := filepath.Join(dir, "main.go"), filepath.Join(dir, "program")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, "go", "build", "-race", "-o", bin, file).CombinedOutput(); err != nil {
		return fmt.Errorf("does not compile: %s", shorten(out))
	}

	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("still running after %v", runTimeout)
	}
	if err != nil {
		return fmt.Errorf("%w: %s", err, shorten(out))
	}
	return nil
}

func shorten(out []byte) string {
	s := strings.TrimSpace(string(out))
	if len(s) > 1000 {
		s = s[:1000] + "..."
	}
	return s
}
