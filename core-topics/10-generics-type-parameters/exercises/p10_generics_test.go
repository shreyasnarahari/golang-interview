package exercises

import (
	"runtime"
	"slices"
	"testing"
	"weak"
)

func TestStackIsLastInFirstOut(t *testing.T) {
	var s Stack[string]
	wantPop := func(want string, wantOK bool) {
		t.Helper()
		if got, ok := s.Pop(); got != want || ok != wantOK {
			t.Errorf("Pop() = %q, %v; want %q, %v", got, ok, want, wantOK)
		}
	}
	wantPop("", false)
	s.Push("a")
	s.Push("b")
	s.Push("c")
	wantPop("c", true)
	wantPop("b", true)
	s.Push("d")
	wantPop("d", true)
	wantPop("a", true)
	wantPop("", false)
}

func TestStackOfInts(t *testing.T) {
	var s Stack[int]
	s.Push(0) // the zero value is a value like any other
	if got, ok := s.Pop(); got != 0 || !ok {
		t.Errorf("Pop() = %d, %v; want 0, true", got, ok)
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop() on an empty stack reported a value")
	}
}

func TestPoppedItemCanBeCollected(t *testing.T) {
	type big struct{ data [1 << 10]byte }
	var s Stack[*big]
	s.Push(new(big))
	popped := func() weak.Pointer[big] {
		p := new(big)
		s.Push(p)
		s.Pop()
		return weak.Make(p) // does not keep p alive
	}()
	runtime.GC()
	if popped.Value() != nil {
		t.Error("the stack still refers to an item that was popped")
	}
	runtime.KeepAlive(&s)
}

func TestDeduplicate(t *testing.T) {
	for _, tt := range []struct{ in, want []string }{
		{nil, nil},
		{[]string{"a"}, []string{"a"}},
		{[]string{"apple", "banana", "apple", "cherry", "banana"}, []string{"apple", "banana", "cherry"}},
		{[]string{"b", "b", "a", "b"}, []string{"b", "a"}},
	} {
		in := slices.Clone(tt.in)
		if got := Deduplicate(in); !slices.Equal(got, tt.want) {
			t.Errorf("Deduplicate(%q) = %q; want %q", tt.in, got, tt.want)
		}
		if !slices.Equal(in, tt.in) {
			t.Errorf("Deduplicate changed its argument from %q to %q", tt.in, in)
		}
	}
	type point struct{ x, y int }
	if got := Deduplicate([]point{{1, 2}, {1, 2}, {2, 1}}); !slices.Equal(got, []point{{1, 2}, {2, 1}}) {
		t.Errorf("Deduplicate of structs = %v", got)
	}
}
