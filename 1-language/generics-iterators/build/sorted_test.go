package sorted

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"testing"
	"weak"
)

func text[K, V any](seq iter.Seq2[K, V]) string {
	var parts []string
	for k, v := range seq {
		parts = append(parts, fmt.Sprintf("%v=%v", k, v))
	}
	return strings.Join(parts, " ")
}

func from(keys ...int) *Map[int, string] {
	m := New[int, string](cmp.Compare[int])
	for _, k := range keys {
		m.Set(k, fmt.Sprint("v", k))
	}
	return m
}

func Test1TheComparisonDecides(t *testing.T) {
	m := New[string, int](func(a, b string) int { // longest first, and case does not matter
		return cmp.Or(-cmp.Compare(len(a), len(b)), strings.Compare(strings.ToLower(a), strings.ToLower(b)))
	})
	for i, k := range []string{"b", "AA", "a", "ccc", "aa"} {
		m.Set(k, i)
	}
	if got, want := text(m.All()), "ccc=3 AA=4 a=2 b=0"; got != want {
		t.Errorf("All = %s; want %s", got, want)
	}
	if v, ok := m.Get("Ccc"); v != 3 || !ok {
		t.Errorf("Get(Ccc) = %d, %v; want 3, true", v, ok)
	}
}

func Test2AgainstAnOrdinaryMap(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	m, model := from(), make(map[int]string)
	for i := range 3000 {
		k, v := rnd.IntN(60), fmt.Sprint(i)
		if rnd.IntN(3) == 0 {
			m.Delete(k)
			delete(model, k)
		} else {
			m.Set(k, v)
			model[k] = v
		}
		if m.Len() != len(model) {
			t.Fatalf("step %d: Len = %d; want %d", i, m.Len(), len(model))
		}
		if got, ok := m.Get(k); got != model[k] || ok != (model[k] != "") {
			t.Fatalf("step %d: Get(%d) = %q, %v; want %q", i, k, got, ok, model[k])
		}
	}
	keys := slices.Sorted(maps.Keys(model))
	var forward, backward []int
	for k, v := range m.All() {
		if forward = append(forward, k); v != model[k] {
			t.Errorf("All yields %d=%s; want %s", k, v, model[k])
		}
	}
	for k := range m.Backward() {
		backward = append(backward, k)
	}
	if !slices.Equal(forward, keys) {
		t.Errorf("All yields the keys %v; want %v", forward, keys)
	}
	slices.Reverse(keys)
	if !slices.Equal(backward, keys) {
		t.Errorf("Backward yields the keys %v; want %v", backward, keys)
	}
}

func Test3Range(t *testing.T) {
	m := from(10, 20, 30, 40)
	for _, tt := range []struct {
		lo, hi int
		want   string
	}{
		{20, 40, "20=v20 30=v30"},
		{15, 35, "20=v20 30=v30"},
		{0, 100, "10=v10 20=v20 30=v30 40=v40"},
		{41, 100, ""},
		{20, 20, ""},
		{30, 10, ""},
	} {
		if got := text(m.Range(tt.lo, tt.hi)); got != tt.want {
			t.Errorf("Range(%d, %d) = %q; want %q", tt.lo, tt.hi, got, tt.want)
		}
	}
	comparisons := 0
	large := New[int, int](func(a, b int) int { comparisons++; return cmp.Compare(a, b) })
	for i := range 5000 {
		large.Set(i, i)
	}
	comparisons = 0
	for range large.Range(4990, 4995) {
	}
	if comparisons > 40 {
		t.Errorf("a range of 5 entries at the end took %d comparisons; want about 20", comparisons)
	}
}

func Test4LoopsMayEndEarly(t *testing.T) {
	m := from(1, 2, 3, 4)
	for name, seq := range map[string]iter.Seq2[int, string]{
		"All": m.All(), "Backward": m.Backward(), "Range": m.Range(1, 4), "Merge": Merge(cmp.Compare[int], m.All(), m.All()),
	} {
		n := 0
		for range seq { // panics if the iterator goes on after break
			if n++; n == 2 {
				break
			}
		}
		if n != 2 {
			t.Errorf("%s: the loop ran %d times; want 2", name, n)
		}
	}
}

// watched yields 0, 2, 4 and so on up to n, and remembers what happened to it.
type watched struct {
	n, asked int
	ended    bool
}

func (w *watched) all() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		defer func() { w.ended = true }()
		for i := 0; i < w.n; i += 2 {
			w.asked++
			if !yield(i, "w") {
				return
			}
		}
	}
}

func Test5Merge(t *testing.T) {
	compare := cmp.Compare[int]
	a, b := from(1, 3, 5, 9), New[int, string](compare)
	for _, k := range []int{2, 3, 9, 10, 11} {
		b.Set(k, "b")
	}
	if got, want := text(Merge(compare, a.All(), b.All())), "1=v1 2=b 3=v3 3=b 5=v5 9=v9 9=b 10=b 11=b"; got != want {
		t.Errorf("Merge = %s; want %s", got, want)
	}
	if got := text(Merge(compare, from().All(), a.All())); got != text(a.All()) {
		t.Errorf("Merge with an empty side = %s", got)
	}
	reverse := func(a, b int) int { return cmp.Compare(b, a) }
	if got, want := text(Merge(reverse, from(1, 4).Backward(), from(2, 3).Backward())), "4=v4 3=v3 2=v2 1=v1"; got != want {
		t.Errorf("Merge in reverse order = %s; want %s", got, want)
	}

	x, y := &watched{n: 1 << 40}, &watched{n: 1 << 40}
	n := 0
	for range Merge(compare, x.all(), y.all()) {
		if n++; n == 4 {
			break
		}
	}
	if !x.ended || !y.ended {
		t.Errorf("after a break, the two sides have ended: %v, %v; want both", x.ended, y.ended)
	}
	if x.asked > 4 || y.asked > 4 {
		t.Errorf("4 entries took %d and %d values; want only what is needed", x.asked, y.asked)
	}
	x, y = &watched{n: 4}, &watched{n: 1 << 40}
	func() {
		defer func() { _ = recover() }()
		for range Merge(compare, x.all(), y.all()) {
			panic("in the body of the loop")
		}
	}()
	if !x.ended || !y.ended {
		t.Errorf("after a panic, the two sides have ended: %v, %v; want both", x.ended, y.ended)
	}
}

func Test6MapValues(t *testing.T) {
	m := New[int, string](func(a, b int) int { return cmp.Compare(b, a) })
	m.Set(1, "a")
	m.Set(3, "ccc")
	lengths := m.MapValues(func(k int, v string) int { return 10*k + len(v) })
	if got, want := text(lengths.All()), "3=33 1=11"; got != want {
		t.Errorf("MapValues = %s; want %s", got, want)
	}
	lengths.Set(2, 0)
	if got, want := text(lengths.All()), "3=33 2=0 1=11"; got != want {
		t.Errorf("the new map does not have the order of the old one: %s; want %s", got, want)
	}
	if m.Len() != 2 {
		t.Error("changing the new map changed the old one")
	}
}

func Test7DeletedEntriesAreReleased(t *testing.T) {
	m := New[int, *[64]byte](cmp.Compare[int])
	v := new([64]byte)
	w := weak.Make(v)
	m.Set(1, nil)
	m.Set(2, v)
	m.Delete(2)
	for range 5 {
		runtime.GC()
		if w.Value() == nil {
			return
		}
	}
	t.Error("the map still refers to a value that was deleted")
	runtime.KeepAlive(m)
}
