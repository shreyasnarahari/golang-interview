package history

import (
	"runtime"
	"slices"
	"testing"
	"weak"
)

func want(t *testing.T, r *Ring[int], values ...int) {
	t.Helper()
	if got := slices.Collect(r.All()); !slices.Equal(got, values) {
		t.Errorf("All yields %v; want %v", got, values)
	}
	if got := r.Snapshot(); !slices.Equal(got, values) {
		t.Errorf("Snapshot = %v; want %v", got, values)
	}
	if r.Len() != len(values) {
		t.Errorf("Len = %d; want %d", r.Len(), len(values))
	}
}

func Test1KeepsTheLastValues(t *testing.T) {
	r := New[int](3)
	want(t, r)
	for v := 1; v <= 3; v++ {
		r.Push(v)
	}
	want(t, r, 1, 2, 3)
	r.Push(4)
	want(t, r, 2, 3, 4)
	for v := 5; v <= 11; v++ {
		r.Push(v)
	}
	want(t, r, 9, 10, 11)
}

func Test1PushAndPopMixed(t *testing.T) {
	for _, capacity := range []int{1, 2, 5} {
		r := New[int](capacity)
		var model []int // an obvious version of the same thing
		for i := range 200 {
			if i%7 < 4 {
				r.Push(i)
				if model = append(model, i); len(model) > capacity {
					model = model[1:]
				}
			} else {
				v, ok := r.Pop()
				if ok != (len(model) > 0) || ok && v != model[0] {
					t.Fatalf("capacity %d, step %d: Pop = %d, %v; the values were %v", capacity, i, v, ok, model)
				}
				if ok {
					model = model[1:]
				}
			}
			want(t, r, model...)
			if t.Failed() {
				t.FailNow()
			}
		}
	}
}

func Test2TheLoopMayEndEarly(t *testing.T) {
	r := New[int](5)
	for v := range 5 {
		r.Push(v)
	}
	var got []int
	for v := range r.All() { // panics if the iterator goes on after break
		got = append(got, v)
		if v == 2 {
			break
		}
	}
	if !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("the loop saw %v; want [0 1 2]", got)
	}
	want(t, r, 0, 1, 2, 3, 4)
}

func Test3SnapshotsAreIndependent(t *testing.T) {
	r := New[int](3)
	r.Push(1)
	r.Push(2)
	r.Push(3)
	s := r.Snapshot()
	s[0] = 99
	_ = append(s[:1], 98)
	want(t, r, 1, 2, 3)
	s = r.Snapshot()
	r.Push(4)
	if !slices.Equal(s, []int{1, 2, 3}) {
		t.Errorf("an old snapshot changed to %v", s)
	}
}

type blob [64]byte

func collected(p weak.Pointer[blob]) bool {
	for range 5 {
		runtime.GC()
		if p.Value() == nil {
			return true
		}
	}
	return false
}

func Test4RemovedValuesAreReleased(t *testing.T) {
	for name, remove := range map[string]func(*Ring[*blob]){
		"Pop":   func(r *Ring[*blob]) { r.Pop() },
		"Clear": func(r *Ring[*blob]) { r.Clear() },
		"Push into a full ring": func(r *Ring[*blob]) {
			for range 3 {
				r.Push(nil)
			}
		},
	} {
		r := New[*blob](3)
		b := new(blob)
		w := weak.Make(b)
		r.Push(b)
		remove(r)
		if !collected(w) {
			t.Errorf("%s: the ring still refers to a value that has left it", name)
		}
		runtime.KeepAlive(r)
	}
}

func Test5NoAllocation(t *testing.T) {
	r := New[int](8)
	if n := testing.AllocsPerRun(100, func() {
		r.Push(1)
		r.Push(2)
		r.Pop()
	}); n != 0 {
		t.Errorf("%v allocations; want 0", n)
	}
}
