// Command measure asks the compiler.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const equal = `func Equal[T comparable](a, b T) bool { return a == b }
`

const box = `type Box[T any] struct{ v T }
func (b Box[T]) Map[U any](f func(T) U) Box[U] { return Box[U]{f(b.v)} }
`

// Each program answers yes if it compiles and runs.
var programs = map[string]string{
	"exact-constraint": `type UserID int
func Sum[T int | float64](ns ...T) (s T) { for _, n := range ns { s += n }; return s }
func main() { println(Sum(UserID(1), UserID(2))) }`,
	"tilde-constraint": `type UserID int
func Sum[T ~int | ~float64](ns ...T) (s T) { for _, n := range ns { s += n }; return s }
func main() { println(Sum(UserID(1), UserID(2))) }`,
	"any-equality": `func Equal[T any](a, b T) bool { return a == b }
func main() { println(Equal(1, 2)) }`,
	"comparable-interface": equal + `func main() { println(Equal[any](1, 2)) }`,
	"comparable-panics":    equal + `func main() { println(Equal[any]([]int{}, []int{})) }`,
	"generic-method":       box + `func main() { println(Box[int]{1}.Map(func(n int) string { return "x" }).v) }`,
	"generic-method-interface": box + `type Mapper interface { Map[U any](f func(int) U) Box[U] }
func main() { var m Mapper = Box[int]{1}; _ = m }`,
}

func main() {
	dir, err := os.MkdirTemp("", "quiz-")
	if err == nil {
		defer func() { _ = os.RemoveAll(dir) }()
		var answers map[string]string
		if answers, err = ask(dir); err == nil {
			err = json.NewEncoder(os.Stdout).Encode(answers)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

func ask(dir string) (map[string]string, error) {
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module quiz\n\ngo 1.27\n"), 0o644); err != nil {
		return nil, err
	}
	answers := make(map[string]string)
	for id, src := range programs {
		file := filepath.Join(dir, "main.go")
		if err := os.WriteFile(file, []byte("package main\n\n"+src+"\n"), 0o644); err != nil {
			return nil, err
		}
		cmd := exec.Command("go", "run", ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		answers[id] = "yes"
		if cmd.Run() != nil {
			answers[id] = "no"
		}
	}
	return answers, nil
}
