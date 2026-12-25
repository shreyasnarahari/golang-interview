// Command measure runs small programs that misuse memory, and looks who notices.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// tool is what looks at a program.
type tool []string

var (
	vet   = tool{"go", "vet", "."}
	run   = tool{"go", "run", "."}
	check = tool{"go", "run", "-gcflags=all=-d=checkptr", "."} // is part of -race
)

const (
	number = `func main() {
	p := new(int)
	n := uintptr(unsafe.Pointer(p))
	runtime.GC()
	println(*(*int)(unsafe.Pointer(n)))
}`
	detour = `func main() {
	p := new(int)
	n := uintptr(unsafe.Pointer(p))
	runtime.GC()
	println(**(**int)(unsafe.Pointer(&n)))
}`
	tooLong = `func main() {
	b := make([]byte, 16)
	s := unsafe.Slice(&b[0], 1000)
	println(len(s), runtime.NumCPU())
}`
	add = `var heap []*[64]byte

func main() {
	a, b := new([64]byte), new([64]byte)
	heap = append(heap, a, b) // on the stack, they would count as one object
	n := uintptr(unsafe.Pointer(b)) - uintptr(unsafe.Pointer(a)) // in one expression, b would count as an origin
	p := unsafe.Add(unsafe.Pointer(a), n)
	println(p, a, b, runtime.NumCPU())
}`
	oddNumber = `func main() {
	b := make([]byte, 32)
	i := 1 + runtime.NumCPU()/1000
	println(*(*uint64)(unsafe.Pointer(&b[i])))
}`
	oddPointer = `func main() {
	b := make([]byte, 32)
	i := 1 + runtime.NumCPU()/1000
	println(*(**int)(unsafe.Pointer(&b[i])) == nil)
}`
	writeString = `func main() {
	s := "constant"
	unsafe.Slice(unsafe.StringData(s), len(s))[0] = 'K'
	println(s, runtime.NumCPU())
}`
	lib = `/*
#include <stdint.h>
struct part { const uint8_t *data; int n; };
static int first(const struct part *p) { return p->data[0]; }
static int byte0(const uint8_t *p) { return p[0]; }
static const uint8_t *kept;
static void keep(const uint8_t *p) { kept = p; }
static int again(void) { return kept[0]; }
static void nothing(void) {}
*/
import "C"
`
	nested = lib + `func main() {
	b := make([]byte, 4)
	p := &C.struct_part{data: (*C.uint8_t)(unsafe.Pointer(&b[0])), n: 4}
	println(C.first(p), runtime.NumCPU())
}`
	pinned = lib + `func main() {
	b := make([]byte, 4)
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(&b[0])
	p := &C.struct_part{data: (*C.uint8_t)(unsafe.Pointer(&b[0])), n: 4}
	println(C.first(p))
}`
	plain = lib + `func main() {
	b := make([]byte, 4)
	println(C.byte0((*C.uint8_t)(unsafe.Pointer(&b[0]))), runtime.NumCPU())
}`
	kept = lib + `func main() {
	b := make([]byte, 4)
	C.keep((*C.uint8_t)(unsafe.Pointer(&b[0])))
	runtime.GC()
	println(C.again())
}`
)

// questions are answered by "yes" if the tool ends with an error.
var questions = map[string]struct {
	src string
	tool
}{
	"vet-number":       {number, vet},
	"vet-detour":       {detour, vet},
	"checkptr-detour":  {detour, check},
	"vet-too-long":     {tooLong, vet},
	"checkptr-long":    {tooLong, check},
	"checkptr-add":     {add, check},
	"checkptr-odd":     {oddNumber, check},
	"checkptr-odd-ptr": {oddPointer, check},
	"write-string":     {writeString, run},
	"cgo-plain":        {plain, run},
	"cgo-nested":       {nested, run},
	"cgo-pinned":       {pinned, run},
	"cgo-kept":         {kept, run},
}

const cost = lib + `
//go:noinline
func nothing() {}

func main() {
	best := func(f func()) float64 {
		least := 1e9
		for range 20 {
			const n = 100_000
			start := time.Now()
			for range n {
				f()
			}
			least = min(least, float64(time.Since(start).Nanoseconds())/n)
		}
		return least
	}
	_ = unsafe.Pointer(nil)
	_ = runtime.NumCPU()
	fmt.Println(best(func() { C.nothing() }) - best(func() {}), best(nothing))
}`

func main() {
	answers := make(map[string]any)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	slots := make(chan struct{}, max(2, runtime.NumCPU()/2))
	for id, q := range questions {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			out, failed, err := try(q.src, q.tool)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w\n%s", id, err, out))
			}
			answers[id] = map[bool]string{true: "yes", false: "no"}[failed]
		})
	}
	wg.Wait() // before the measurement of time
	out, failed, err := try(cost, run)
	fields := strings.Fields(out)
	if err == nil && !failed && len(fields) == 2 {
		answers["cgo-cost"], err = strconv.ParseFloat(fields[0], 64)
	} else if err == nil {
		err = fmt.Errorf("cgo-cost: %s", out)
	}
	if err := errors.Join(append(errs, err)...); err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(answers)
}

// broken matches a failure of the compiler, which answers no question.
var broken = regexp.MustCompile(`(?m)^\./main\.go:\d+:\d+: (undefined|declared|cannot use|syntax|".*" imported)|build constraints|C compiler`)

func try(src string, t tool) (out string, failed bool, err error) {
	dir, err := os.MkdirTemp("", "quiz-")
	if err != nil {
		return "", false, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	imports := "import (\"runtime\"; \"unsafe\")\n"
	if strings.Contains(src, "time.Now") {
		imports = "import (\"fmt\"; \"runtime\"; \"time\"; \"unsafe\")\n"
	}
	// The comment with C code belongs directly above import "C", and that before the others.
	head, body := "", src
	if rest, ok := strings.CutPrefix(src, lib); ok {
		head, body = lib, rest
	}
	for name, data := range map[string]string{
		"go.mod":  "module quiz\n\ngo 1.27\n",
		"main.go": "package main\n\n" + head + imports + body + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			return "", false, err
		}
	}
	cmd := exec.Command(t[0], t[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "CGO_ENABLED=1")
	data, runErr := cmd.CombinedOutput()
	if broken.Match(data) {
		return string(data), false, errors.New("the program does not compile")
	}
	return strings.TrimSpace(string(data)), runErr != nil, nil
}
