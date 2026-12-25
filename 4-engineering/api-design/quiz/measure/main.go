// Command measure changes a library in the ways that the questions describe, and builds the
// client of a stranger against both versions.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// A change is the library before and after, and a client.
type change struct{ before, after, client string }

const (
	sender = "type Sender interface{ Send(string) error }\n"
	impl   = "type mine struct{}\nfunc (mine) Send(string) error { return nil }\n"
)

var changes = map[string]change{
	"method-on-struct": {
		"type Client struct{}\n",
		"type Client struct{}\nfunc (*Client) Close() {}\n",
		"type Pool struct{}\nfunc (*Pool) Close() {}\ntype both struct{ *lib.Client; *Pool }\nfunc main() { both{new(lib.Client), new(Pool)}.Close() }",
	},
	"method-on-interface": {
		sender + "func Use(Sender) {}\n",
		"type Sender interface{ Send(string) error; Flush() }\nfunc Use(Sender) {}\n",
		impl + "func main() { lib.Use(mine{}) }",
	},
	"field-unkeyed":    {"type Point struct{ X, Y int }\n", "type Point struct{ X, Y, Z int }\n", "func main() { _ = lib.Point{1, 2} }"},
	"field-keyed":      {"type Point struct{ X, Y int }\n", "type Point struct{ X, Y, Z int }\n", "func main() { _ = lib.Point{X: 1, Y: 2} }"},
	"field-comparable": {"type Point struct{ X, Y int }\n", "type Point struct{ X, Y int; Tags []string }\n", "func main() { _ = map[lib.Point]bool{} }"},
	"variadic-call": {
		sender + "type Client struct{}\nfunc New(Sender) *Client { return nil }\n",
		sender + "type Client struct{}\ntype Option func()\nfunc New(Sender, ...Option) *Client { return nil }\n",
		impl + "func main() { lib.New(mine{}) }",
	},
	"variadic-value": {
		sender + "type Client struct{}\nfunc New(Sender) *Client { return nil }\n",
		sender + "type Client struct{}\ntype Option func()\nfunc New(Sender, ...Option) *Client { return nil }\n",
		"var create func(lib.Sender) *lib.Client = lib.New\nfunc main() { create(nil) }",
	},
	"wider-parameter": {
		"import \"os\"\nfunc Read(*os.File) {}\n",
		"import \"io\"\nfunc Read(io.Reader) {}\n",
		"func main() { lib.Read(os.Stdin) }",
	},
	"concrete-result": {
		"import (\"io\"; \"os\")\nfunc Open() io.Reader { return os.Stdin }\n",
		"import \"os\"\ntype File struct{ *os.File }\nfunc Open() *File { return nil }\n",
		"func main() { r := lib.Open(); r = strings.NewReader(\"\"); _ = r }",
	},
	"type-parameter": {
		"func Max(a, b int) int { return max(a, b) }\n",
		"import \"cmp\"\nfunc Max[T cmp.Ordered](a, b T) T { return max(a, b) }\n",
		"func main() { f := lib.Max; f(1, 2) }",
	},
	// The client runs, and its exit code says whether the number still matches.
	"constant-in-the-middle": {
		"const ( New = iota; Running; Done )\n",
		"const ( New = iota; Waiting; Running; Done )\n",
		"const fromFile = 2\nfunc main() { if lib.Done != fromFile { os.Exit(1) } }",
	},
}

func main() {
	answers := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	for id, c := range changes {
		wg.Go(func() {
			before, err1 := works(c.before, c.client)
			after, err2 := works(c.after, c.client)
			mu.Lock()
			defer mu.Unlock()
			if err := errors.Join(err1, err2); err != nil {
				errs = append(errs, err)
			} else if !before {
				errs = append(errs, fmt.Errorf("%s: the client does not work with the old version either", id))
			}
			answers[id] = map[bool]string{true: "yes", false: "no"}[after]
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(answers)
}

// slots keeps the compilers from taking the whole machine.
var slots = make(chan struct{}, 3)

func works(lib, client string) (bool, error) {
	slots <- struct{}{}
	defer func() { <-slots }()
	dir, err := os.MkdirTemp("", "quiz-")
	if err != nil {
		return false, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	imports := "import \"quiz/lib\"\n"
	switch {
	case strings.Contains(client, "os."):
		imports = "import (\"os\"; \"quiz/lib\")\n"
	case strings.Contains(client, "strings."):
		imports = "import (\"strings\"; \"quiz/lib\")\n"
	}
	for name, src := range map[string]string{
		"go.mod":     "module quiz\n\ngo 1.27\n",
		"lib/lib.go": "package lib\n\n" + lib,
		"main.go":    "package main\n\n" + imports + client + "\n",
	} {
		file := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(src), 0o644)); err != nil {
			return false, err
		}
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	return cmd.Run() == nil, nil
}
