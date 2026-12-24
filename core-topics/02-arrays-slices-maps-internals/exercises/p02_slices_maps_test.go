package exercises

import (
	"maps"
	"slices"
	"testing"
)

func TestSafeAppend3Index(t *testing.T) {
	spare := make([]int, 5, 16)
	copy(spare, []int{1, 2, 3, 4, 5})
	for name, src := range map[string][]int{
		"full":           {10, 20, 30, 40, 50},
		"spare capacity": spare,
	} {
		for _, r := range [][2]int{{1, 3}, {0, 0}, {2, 2}, {0, 5}, {3, 5}, {5, 5}} {
			start, end := r[0], r[1]
			all := src[:cap(src)] // includes what lies beyond len(src)
			before := slices.Clone(all)
			want := append(slices.Clone(src[start:end]), 99)

			got := SafeAppend3Index(src, start, end, 99)
			if !slices.Equal(got, want) {
				t.Errorf("%s: SafeAppend3Index(src, %d, %d, 99) = %v; want %v", name, start, end, got, want)
			}
			if !slices.Equal(all, before) {
				t.Errorf("%s: [%d:%d] changed the backing array from %v to %v", name, start, end, before, all)
				copy(all, before)
			}
			// Writing to the result must not reach the source either.
			for i := range got {
				got[i] = -1
			}
			if !slices.Equal(all, before) {
				t.Errorf("%s: [%d:%d] the result shares memory with the source", name, start, end)
				copy(all, before)
			}
		}
	}
}

func TestInvertMap(t *testing.T) {
	for _, tt := range []struct {
		in   map[string]int
		want map[int]string
	}{
		{nil, map[int]string{}},
		{map[string]int{"one": 1, "two": 2}, map[int]string{1: "one", 2: "two"}},
		{map[string]int{"": 0, "minus": -7}, map[int]string{0: "", -7: "minus"}},
	} {
		if got := InvertMap(tt.in); !maps.Equal(got, tt.want) {
			t.Errorf("InvertMap(%v) = %v; want %v", tt.in, got, tt.want)
		}
	}
}

func TestInvertMapDuplicateValues(t *testing.T) {
	got := InvertMap(map[string]int{"a": 1, "b": 1, "c": 2})
	if len(got) != 2 || got[2] != "c" || got[1] != "a" && got[1] != "b" {
		t.Errorf("InvertMap = %v; want 2: c, and 1: a or b", got)
	}
}
