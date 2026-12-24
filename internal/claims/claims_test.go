// Package claims checks technical statements made in the notes and question
// banks. Each test is named after the claim that it backs. When a new Go version
// changes an implementation detail, a test here fails, and the comment on it says
// which text to correct.
//
// A path such as 06/hard.md means real-interview-q/recall/06-*/hard.md. The others are
// complete.
//
// Some claims are about what the compiler does, so their tests compile a small
// program. The tests assume that they are built without -race, which changes how
// much is allocated.
package claims

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"
)

// compile builds a main package that consists of src. It returns the path of the
// binary and what the go command printed.
func compile(t *testing.T, src string, flags ...string) (bin, output string, err error) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module claim\n\ngo 1.27\n", "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin = filepath.Join(dir, "claim")
	args := append([]string{"build", "-o", bin}, flags...)
	cmd := exec.CommandContext(t.Context(), "go", append(args, ".")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	return bin, string(out), err
}

func mustCompile(t *testing.T, src string, flags ...string) (bin, output string) {
	t.Helper()
	bin, output, err := compile(t, src, flags...)
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	return bin, output
}

// wantCompileError checks that src does not compile, for the stated reason.
func wantCompileError(t *testing.T, src, reason string) {
	t.Helper()
	_, output, err := compile(t, src)
	if err == nil {
		t.Errorf("the program compiles; want an error that mentions %q:\n%s", reason, src)
	} else if !strings.Contains(output, reason) {
		t.Errorf("the error does not mention %q:\n%s", reason, output)
	}
}

func wantAllocs(t *testing.T, what string, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("%s: %v allocations; want %v", what, got, want)
	}
}

// metric reads one uint64 from runtime/metrics.
func metric(t *testing.T, name string) uint64 {
	t.Helper()
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	if s[0].Value.Kind() != metrics.KindUint64 {
		t.Fatalf("runtime/metrics has no counter %s", name)
	}
	return s[0].Value.Uint64()
}

// Sinks keep the compiler from removing or stack-allocating what a test measures.
var (
	anySink    any
	intSink    int
	stringSink string
)

// 01/medium.md: bytes.Buffer.String copies; strings.Builder.String does not.
func TestBufferStringCopiesAndBuilderStringDoesNot(t *testing.T) {
	var buf bytes.Buffer
	var b strings.Builder
	buf.WriteString("some text that is longer than 32 bytes")
	b.WriteString("some text that is longer than 32 bytes")
	wantAllocs(t, "bytes.Buffer.String", 1, func() { stringSink = buf.String() })
	wantAllocs(t, "strings.Builder.String", 0, func() { stringSink = b.String() })
}

// 02/medium.md: maps never shrink their storage.
func TestMapKeepsItsStorageAfterDelete(t *testing.T) {
	live := func() uint64 {
		runtime.GC()
		return metric(t, "/memory/classes/heap/objects:bytes")
	}
	before := live()
	m := make(map[int]int)
	for i := range 1_000_000 {
		m[i] = i
	}
	full := live() - before
	for i := range 1_000_000 {
		delete(m, i)
	}
	if empty := live() - before; empty < full*9/10 {
		t.Errorf("a map of %d KiB shrank to %d KiB after deleting every key", full>>10, empty>>10)
	}
	runtime.KeepAlive(m)
}

// 02/real-interview-q-a.md: []*T gives the garbage collector more work than []T,
// also when T contains pointers. Measured at about 5 times for this record.
func TestSliceOfPointersCostsMoreToMark(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1)) // only collect when asked to
	type record struct {
		name  *string
		value [3]int
	}
	const n = 500_000
	markCPU := func() float64 {
		s := []metrics.Sample{
			{Name: "/cpu/classes/gc/mark/dedicated:cpu-seconds"},
			{Name: "/cpu/classes/gc/mark/idle:cpu-seconds"},
		}
		metrics.Read(s)
		return s[0].Value.Float64() + s[1].Value.Float64()
	}
	cost := func(data any) float64 {
		runtime.GC()
		before := markCPU()
		for range 5 {
			runtime.GC()
		}
		runtime.KeepAlive(data)
		return markCPU() - before
	}

	values := make([]record, n)
	for i := range values {
		values[i] = record{name: &stringSink, value: [3]int{i}}
	}
	valueCost := cost(values)
	pointers := make([]*record, n)
	for i := range pointers {
		pointers[i] = new(values[i])
	}
	if pointerCost := cost(pointers); pointerCost < 1.5*valueCost {
		t.Errorf("marking took %.1f ms of CPU for []*T and %.1f ms for []T; want clearly more for []*T",
			1000*pointerCost, 1000*valueCost)
	}
}

// 03/hard.md: a defer in a loop uses a heap record (deferproc). Outside a loop it
// is open-coded, or uses a stack record (deferprocStack).
func TestDeferInLoopUsesHeapRecord(t *testing.T) {
	_, asm := mustCompile(t, `package main

import "os"

//go:noinline
func inLoop(n int) { for i := range n { defer println(i) } }

//go:noinline
func openCoded(n int) { defer println(n) }

func main() { inLoop(len(os.Args)); openCoded(len(os.Args)) }
`, "-gcflags=-S")
	calls := func(fn string) string {
		_, body, ok := strings.Cut(asm, "main."+fn+" STEXT")
		if !ok {
			t.Fatalf("no assembly for %s", fn)
		}
		body, _, _ = strings.Cut(body, " STEXT")
		return strings.Join(regexp.MustCompile(`CALL\s+runtime\.deferproc\w*`).FindAllString(body, -1), "\n")
	}
	if got := calls("inLoop"); !strings.Contains(got, "deferproc") || strings.Contains(got, "deferprocStack") {
		t.Errorf("the defer in a loop calls %q; want runtime.deferproc", got)
	}
	if got := calls("openCoded"); got != "" {
		t.Errorf("the defer outside a loop calls %q; want no call to the runtime", got)
	}
}

// 03/real-interview-q-a.md: a panic prints one goroutine's stack by default, and
// all of them with GOTRACEBACK=all.
func TestPanicPrintsOnlyThePanickingGoroutine(t *testing.T) {
	bin, _ := mustCompile(t, `package main

import "time"

func main() {
	for range 3 {
		go func() { select {} }()
	}
	time.Sleep(50 * time.Millisecond)
	panic("boom")
}
`)
	stacks := func(env string) int {
		cmd := exec.CommandContext(t.Context(), bin)
		cmd.Env = append(os.Environ(), env)
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("the program did not crash")
		}
		return len(regexp.MustCompile(`(?m)^goroutine \d+ .*\[`).FindAll(out, -1))
	}
	if got := stacks("GOTRACEBACK="); got != 1 {
		t.Errorf("a panic printed %d goroutines; want 1", got)
	}
	if got := stacks("GOTRACEBACK=all"); got != 4 {
		t.Errorf("with GOTRACEBACK=all a panic printed %d goroutines; want 4", got)
	}
}

// 04/hard.md, 04/real-interview-q-a.md: whether a value is boxed depends on
// whether it is pointer-shaped, not on whether it is larger than a word.
func TestBoxingDependsOnShapeNotSize(t *testing.T) {
	n, small, p := os.Getpid()+1000, 7, new(int)
	wantAllocs(t, "a word-sized int", 1, func() { n++; anySink = n })
	wantAllocs(t, "a pointer", 0, func() { anySink = p })
	wantAllocs(t, "a struct with one pointer field", 0, func() { anySink = struct{ p *int }{p} })
	wantAllocs(t, "a map", 0, func() { anySink = map[int]int(nil) })
	// Special cases of the current implementation.
	wantAllocs(t, "an int below 256", 0, func() { small = (small + 1) % 256; anySink = small })
	wantAllocs(t, "a constant", 0, func() { anySink = 123456789 })
}

// 04/hard.md: the padding in Bad is before d, not after it.
func TestStructPadding(t *testing.T) {
	type bad struct {
		a bool
		b int64
		c bool
		d int32
	}
	type good struct {
		b    int64
		d    int32
		a, c bool
	}
	size := unsafe.Sizeof(bad{a: true, b: 1, c: true, d: 1})
	var v bad
	if c, d := unsafe.Offsetof(v.c), unsafe.Offsetof(v.d); c != 16 || d != 20 {
		t.Errorf("c is at %d and d at %d; want 16 and 20, with 3 bytes of padding in between", c, d)
	}
	if end := unsafe.Offsetof(v.d) + unsafe.Sizeof(v.d); end != size {
		t.Errorf("d ends at %d of %d bytes; want no trailing padding", end, size)
	}
	if got := unsafe.Sizeof(good{b: 1, d: 1, a: true, c: true}); got != 16 {
		t.Errorf("good is %d bytes; want 16", got)
	}
}

type base struct{}

func (base) Close() error { return nil }

// 04/real-interview-q-a.md: embedding a struct promotes its methods, so the
// outer type satisfies the same interfaces.
func TestEmbeddedStructSatisfiesInterfaces(t *testing.T) {
	type wrapper struct{ base }
	var v any = wrapper{}
	if _, ok := v.(interface{ Close() error }); !ok {
		t.Error("wrapper does not have the promoted method Close")
	}
}

// 04/hard.md, 10/hard.md, 10/real-interview-q-a.md: instantiations
// share code when the underlying types are identical, or when both are pointers.
// Equal size and layout are not enough.
func TestInstantiationsShareCodeByUnderlyingType(t *testing.T) {
	bin, _ := mustCompile(t, `package main

type MyInt int

type Key struct{ id int }

//go:noinline
func Show[T any](v T) { println(any(v) != nil) }

func main() {
	Show(1); Show(MyInt(1)); Show(uint(1)); Show(1.5); Show("s")
	Show(new(int)); Show(new(string)); Show(new(Key))
}
`)
	out, err := exec.CommandContext(t.Context(), "go", "tool", "nm", bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	var shapes []string
	for _, m := range regexp.MustCompile(`(?m) T main\.Show\[go\.shape\.(\S+)\]$`).FindAllSubmatch(out, -1) {
		shapes = append(shapes, string(m[1]))
	}
	slices.Sort(shapes)
	// MyInt has no body of its own, and neither do two of the three pointers.
	want := []string{"*uint8", "float64", "int", "string", "uint"}
	if !slices.Equal(shapes, want) {
		t.Errorf("Show was compiled for the shapes %q; want %q", shapes, want)
	}
}

//go:noinline
func variableMake(n int) int { return len(make([]byte, n)) }

//go:noinline
func constantMake64K() byte { b := make([]byte, 64<<10); return b[len(b)-1] }

//go:noinline
func constantMakeOver64K() byte { b := make([]byte, 64<<10+1); return b[len(b)-1] }

//go:noinline
func declared128K() byte { var a [128 << 10]byte; return a[variableMake(9)] }

//go:noinline
func declaredOver128K() byte { var a [128<<10 + 1]byte; return a[variableMake(9)] }

// 05/medium.md, 05/hard.md, 3-runtime/allocation/NOTES.md: the stack limit is 32 bytes for a make with
// a variable size, 64 KiB for one with a constant size and for other implicit
// variables, and 128 KiB for declared variables.
func TestStackAllocationLimits(t *testing.T) {
	wantAllocs(t, "make([]byte, n) with n=32", 0, func() { intSink = variableMake(32) })
	wantAllocs(t, "make([]byte, n) with n=33", 1, func() { intSink = variableMake(33) })
	wantAllocs(t, "make of a constant 64 KiB", 0, func() { constantMake64K() })
	wantAllocs(t, "make of a constant 64 KiB + 1", 1, func() { constantMakeOver64K() })
	wantAllocs(t, "a variable of 128 KiB", 0, func() { declared128K() })
	wantAllocs(t, "a variable of 128 KiB + 1", 1, func() { declaredOver128K() })
}

// 06/easy.md: a send on a buffered channel also happens before the receive that
// gets the value, so the receiver may read what the sender wrote earlier.
func TestBufferedSendHappensBeforeReceive(t *testing.T) {
	const program = `package main

import "time"

var _ = time.Sleep

func main() {
	data, ready := 0, make(chan bool, 1)
	go func() { data = 42; ready <- true }()
	WAIT
	if data != 42 { panic(data) }
}
`
	run := func(wait string) (string, error) {
		bin, _ := mustCompile(t, strings.Replace(program, "WAIT", wait, 1), "-race")
		out, err := exec.CommandContext(t.Context(), bin).CombinedOutput()
		return string(out), err
	}
	if out, err := run("<-ready"); err != nil {
		t.Errorf("the race detector objects to the hand-off: %v\n%s", err, out)
	}
	// Without the receive there is no edge, however long we wait.
	if out, err := run("time.Sleep(50 * time.Millisecond)"); err == nil || !strings.Contains(out, "DATA RACE") {
		t.Errorf("the race detector accepts reading after a sleep: %v\n%s", err, out)
	}
}

// 06/hard.md, 06/real-interview-q-a.md: since Go 1.23 the garbage collector
// frees a ticker that nothing refers to, so time.Tick does not leak.
func TestTickDoesNotLeak(t *testing.T) {
	const n = 10_000
	runtime.GC()
	before := metric(t, "/gc/heap/objects:objects")
	for range n {
		time.Tick(time.Hour)
	}
	runtime.GC()
	runtime.GC()
	if after := metric(t, "/gc/heap/objects:objects"); after > before+n/10 {
		t.Errorf("%d objects are left of %d abandoned tickers", after-before, n)
	}
}

// 07/medium.md: OnceFunc, OnceValue and OnceValues never retry. If f panics,
// every call panics with the same value.
func TestOnceFuncPanicsAgainAndNeverRetries(t *testing.T) {
	calls := 0
	fail := func() { calls++; panic("boom") }
	for name, once := range map[string]func(){
		"OnceFunc":   sync.OnceFunc(fail),
		"OnceValue":  func(f func() int) func() { return func() { f() } }(sync.OnceValue(func() int { fail(); return 0 })),
		"OnceValues": func(f func() (int, error)) func() { return func() { _, _ = f() } }(sync.OnceValues(func() (int, error) { fail(); return 0, nil })),
	} {
		calls = 0
		for i := range 3 {
			func() {
				defer func() {
					if v := recover(); v != "boom" {
						t.Errorf("%s: call %d panicked with %v; want boom", name, i+1, v)
					}
				}()
				once()
			}()
		}
		if calls != 1 {
			t.Errorf("%s ran the function %d times; want 1", name, calls)
		}
	}

	// Once.Do differs: later calls return normally.
	var once sync.Once
	func() {
		defer func() { _ = recover() }()
		once.Do(fail)
	}()
	once.Do(func() { t.Error("Once.Do retried after a panic") })
}

// 10/hard.md, 10/real-interview-q-a.md: Go 1.27 added methods with
// their own type parameters. Interface methods still cannot have any.
func TestGenericMethods(t *testing.T) {
	bin, _ := mustCompile(t, `package main

type Stack[T any] struct{ items []T }

func (s Stack[T]) Map[U any](f func(T) U) Stack[U] {
	var out Stack[U]
	for _, v := range s.items {
		out.items = append(out.items, f(v))
	}
	return out
}

func main() {
	s := Stack[int]{[]int{1, 2}}.Map(func(n int) string { return "ab"[:n] })
	if len(s.items) != 2 || s.items[1] != "ab" { panic("wrong result") }
}
`)
	if out, err := exec.CommandContext(t.Context(), bin).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	wantCompileError(t, `package main

type Mapper interface{ Map[U any](f func(int) U) []U }

func main() {}
`, "type parameters")
}

// 10/easy.md: values constrained by any cannot be compared with ==.
func TestAnyConstraintDoesNotAllowEquality(t *testing.T) {
	wantCompileError(t, `package main

func Equal[T any](a, b T) bool { return a == b }

func main() { println(Equal(1, 1)) }
`, "incomparable types")
}

// 12/easy.md, 12/hard.md: since Go 1.18 the heap goal is
// live + (live + GC roots) * GOGC/100, and the roots include goroutine stacks.
func TestHeapGoalIncludesRoots(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(100))
	kept := make([]*[1024]byte, 32<<10) // 32 MiB
	for i := range kept {
		kept[i] = new([1024]byte)
	}
	// A deep call chain makes a large stack, which the collector has to scan.
	ready, release := make(chan bool), make(chan bool)
	var deep func(n int) int
	deep = func(n int) int {
		var frame [64]*int
		if n == 0 {
			ready <- true
			<-release
			return 0
		}
		frame[n%64] = new(int)
		return deep(n-1) + *frame[n%64]
	}
	go deep(40_000)
	<-ready
	runtime.GC()
	runtime.GC()

	live := float64(metric(t, "/gc/heap/live:bytes"))
	roots := float64(metric(t, "/gc/scan/stack:bytes") + metric(t, "/gc/scan/globals:bytes"))
	goal := float64(metric(t, "/gc/heap/goal:bytes"))
	close(release)
	runtime.KeepAlive(kept)
	if roots < live/3 {
		t.Fatalf("the roots are only %.1f MiB, too few to tell the formulas apart", roots/(1<<20))
	}
	if want := live + (live + roots); goal < want*0.98 || goal > want*1.02 {
		t.Errorf("the goal is %.1f MiB; the formula gives %.1f, or %.1f without roots",
			goal/(1<<20), want/(1<<20), 2*live/(1<<20))
	}
}

// 13/hard.md: arithmetic that starts at &s.b points past b. It must start at &s.
func TestFieldArithmeticStartsAtTheStruct(t *testing.T) {
	type pair struct{ a, b, c int64 }
	s := new(pair)
	field := unsafe.Pointer(&s.b)
	if wrong := unsafe.Pointer(uintptr(unsafe.Pointer(&s.b)) + unsafe.Offsetof(s.b)); wrong != unsafe.Pointer(&s.c) {
		t.Error("&s.b + Offsetof(s.b) does not point at the next field")
	}
	if p := unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.b)); p != field {
		t.Error("&s + Offsetof(s.b) does not point at b")
	}
	if p := unsafe.Add(unsafe.Pointer(s), unsafe.Offsetof(s.b)); p != field {
		t.Error("unsafe.Add(&s, Offsetof(s.b)) does not point at b")
	}
}

// 13/hard.md: reflect.ValueOf(x) cannot be set because it is not addressable. An
// unexported field is addressable but read-only. These are two separate flags.
func TestReflectAddressableAndReadOnlyDiffer(t *testing.T) {
	x := struct{ Exported, hidden int }{}
	if v := reflect.ValueOf(x).Field(0); v.CanAddr() || v.CanSet() {
		t.Error("a field of a copy is addressable")
	}
	elem := reflect.ValueOf(&x).Elem()
	if v := elem.Field(0); !v.CanAddr() || !v.CanSet() {
		t.Error("an exported field behind a pointer cannot be set")
	}
	if v := elem.Field(1); !v.CanAddr() || v.CanSet() {
		t.Error("an unexported field behind a pointer is not addressable and read-only")
	}
}

// 13/hard.md: checkptr=2 moves the operands of unsafe.Pointer conversions to the
// heap, where the runtime knows the bounds of every object.
func TestCheckptr2ForcesHeapAllocation(t *testing.T) {
	const program = `package main

import "unsafe"

//go:noinline
func low(n int64) int32 { return *(*int32)(unsafe.Pointer(&n)) }

func main() { println(low(7)) }
`
	for level, want := range map[string]bool{"1": false, "2": true} {
		_, out := mustCompile(t, program, "-gcflags=-m -d=checkptr="+level)
		if got := strings.Contains(out, "moved to heap: n"); got != want {
			t.Errorf("with checkptr=%s, n moved to the heap: %v; want %v\n%s", level, got, want, out)
		}
	}
}

// These functions block in one way each. The block profile shows their names.

//go:noinline
func waitUnbuffered() {
	c := make(chan int)
	go func() { time.Sleep(20 * time.Millisecond); c <- 1 }()
	<-c
}

//go:noinline
func waitBuffered() {
	c := make(chan int, 1)
	go func() { time.Sleep(20 * time.Millisecond); c <- 1 }()
	<-c
}

//go:noinline
func waitSelect() {
	c := make(chan int, 1)
	go func() { time.Sleep(20 * time.Millisecond); c <- 1 }()
	select {
	case <-c:
	case <-time.After(time.Minute):
	}
}

//go:noinline
func waitSleep() { time.Sleep(20 * time.Millisecond) }

// 14/medium.md: the block profile covers all channel operations,
// buffered or not, and select. It does not cover time.Sleep.
func TestBlockProfileCoversChannelsButNotSleep(t *testing.T) {
	runtime.SetBlockProfileRate(1)
	defer runtime.SetBlockProfileRate(0)
	waitUnbuffered()
	waitBuffered()
	waitSelect()
	waitSleep()
	var buf bytes.Buffer
	if err := pprof.Lookup("block").WriteTo(&buf, 1); err != nil {
		t.Fatal(err)
	}
	for fn, want := range map[string]bool{"waitUnbuffered": true, "waitBuffered": true, "waitSelect": true, "waitSleep": false} {
		if got := strings.Contains(buf.String(), "claims."+fn+"+"); got != want {
			t.Errorf("%s is in the block profile: %v; want %v", fn, got, want)
		}
	}
}
