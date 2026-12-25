package claims

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unique"
	"unsafe"
)

type left struct{}
type right struct{}

func (left) String() string  { return "left" }
func (right) String() string { return "right" }

type both struct {
	left
	right
}

// 1-language/methods-interfaces/NOTES.md and EXPLAIN.md: two promoted methods at the same
// depth cancel each other out. Only the direct call does not compile.
func TestAmbiguousMethodsAreNotPromoted(t *testing.T) {
	if _, ok := any(both{left{}, right{}}).(fmt.Stringer); ok {
		t.Error("a type with two promoted String methods is a fmt.Stringer")
	}
	wantCompileError(t, `package main

type a struct{}
type b struct{}
func (a) String() string { return "" }
func (b) String() string { return "" }
type both struct { a; b }
func main() { println(both{}.String()) }
`, "ambiguous selector")
}

// 1-language/methods-interfaces/NOTES.md: a method with a pointer receiver needs an
// address, and does not count for the value.
func TestPointerReceiversNeedAnAddress(t *testing.T) {
	const counter = `package main

type Counter struct{ n int }
func (c *Counter) Inc() { c.n++ }
type Incer interface{ Inc() }
`
	mustCompile(t, counter+`func main() { var c Counter; c.Inc(); var i Incer = &c; i.Inc() }`)
	wantCompileError(t, counter+`func main() { var i Incer = Counter{}; i.Inc() }`, "method Inc has pointer receiver")
	wantCompileError(t, counter+`func main() { m := map[string]Counter{}; m["a"].Inc() }`, "cannot call pointer method Inc")
}

// 1-language/methods-interfaces/NOTES.md: comparing two interfaces that hold slices
// panics.
func TestComparingInterfacesCanPanic(t *testing.T) {
	defer func() {
		if e, ok := recover().(runtime.Error); !ok || !strings.Contains(e.Error(), "uncomparable") {
			t.Errorf("recovered %v; want a run-time error", e)
		}
	}()
	var a, b any = []int{}, []int{}
	t.Errorf("a == b is %v", a == b)
}

// 1-language/values-memory/EXPLAIN.md: whether two slices share memory after an append
// depends on the capacity.
func TestAppendSharesIfTheCapacityAllowsIt(t *testing.T) {
	for capacity, want := range map[int]int{4: 2, 3: 1} {
		a := make([]int, 3, capacity)
		b := append(a, 1)
		_ = append(a, 2)
		if b[3] != want {
			t.Errorf("with the capacity %d, b[3] is %d; want %d", capacity, b[3], want)
		}
	}
}

// 1-language/values-memory/NOTES.md: slices.Delete sets the freed elements to zero, an
// invalid byte has the width 1 in a range loop, and a unique.Handle is one pointer.
func TestSmallMemoryClaims(t *testing.T) {
	a := []int{1, 2, 3}
	_ = slices.Delete(a, 0, 1)
	if a[2] != 0 {
		t.Errorf("after slices.Delete, the array is %v; want a 0 at its end", a)
	}
	var positions []int
	for i := range "a\xffb" {
		positions = append(positions, i)
	}
	if !slices.Equal(positions, []int{0, 1, 2}) {
		t.Errorf("positions %v; want 0, 1, 2", positions)
	}
	if unsafe.Sizeof(unique.Make("x")) != unsafe.Sizeof(uintptr(0)) {
		t.Error("a unique.Handle is larger than a pointer")
	}
}

// 1-language/failure/NOTES.md: errors.Join, several %w, arguments of defer, and panic(nil).
func TestFailureClaims(t *testing.T) {
	if errors.Join(nil, nil) != nil {
		t.Error("errors.Join(nil, nil) is not nil")
	}
	a, b := errors.New("a"), errors.New("b")
	if err := fmt.Errorf("%w and %w", a, b); !errors.Is(err, a) || !errors.Is(err, b) {
		t.Error("fmt.Errorf with two %w does not match both")
	}
	n, seen := 1, 0
	func() {
		defer func(v int) { seen = v }(n)
		n = 2
	}()
	if seen != 1 {
		t.Errorf("a deferred call got the argument %d; want the value at the defer statement", seen)
	}
	defer func() {
		if _, ok := recover().(*runtime.PanicNilError); !ok {
			t.Error("panic(nil) is not a *runtime.PanicNilError")
		}
	}()
	panic(nil)
}

// 1-language/generics-iterators/NOTES.md: an iterator that calls yield after it returned
// false makes the program panic.
func TestYieldAfterTheEndPanics(t *testing.T) {
	defer func() {
		if v := recover(); v == nil || !strings.Contains(fmt.Sprint(v), "range function continued iteration") {
			t.Errorf("recovered %v; want a panic about the continued iteration", v)
		}
	}()
	for range func(yield func() bool) { yield(); yield() } {
		break
	}
}

// 1-language/failure/NOTES.md: io.EOF is compared with ==, so it must not be wrapped by a
// Reader. io.ReadAll is an example of code that relies on it.
func TestWrappedEOFIsAnError(t *testing.T) {
	if _, err := io.ReadAll(wrappedEOF{}); err == nil {
		t.Error("io.ReadAll accepts a wrapped io.EOF as the end")
	}
}

type wrappedEOF struct{}

func (wrappedEOF) Read([]byte) (int, error) { return 0, fmt.Errorf("end: %w", io.EOF) }

type ids []int

// 1-language/generics-iterators/NOTES.md: S ~[]E keeps the type of the argument.
func TestSliceConstraintKeepsTheType(t *testing.T) {
	plain := func(s any) string { return fmt.Sprintf("%T", s) }
	if got := plain(slices.Clone(ids{1})); got != "claims.ids" {
		t.Errorf("slices.Clone returns a %s; want claims.ids", got)
	}
	if got := plain(cloneElements(ids{1})); got != "[]int" {
		t.Errorf("Clone[E any](s []E) []E returns a %s; want []int", got)
	}
}

func cloneElements[E any](s []E) []E { return append([]E(nil), s...) }
