package drill

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
)

func TestSplit(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	first, rest := Split(s, 2)
	if !slices.Equal(first, []int{1, 2}) || !slices.Equal(rest, []int{3, 4, 5}) {
		t.Fatalf("Split = %v, %v", first, rest)
	}
	_ = append(first, 99)
	if rest[0] != 3 {
		t.Errorf("appending to the first part changed the second one to %v", rest)
	}
	first[0] = 7
	if s[0] != 7 {
		t.Error("the parts are copies; want them to share the memory of s")
	}
	for _, i := range []int{0, 5} {
		if a, b := Split(s, i); len(a) != i || len(b) != 5-i {
			t.Errorf("Split(s, %d) = %v, %v", i, a, b)
		}
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"a\nb\nc": "a", "only": "only", "": "", "\nx": ""} {
		if got := Title(in); got != want {
			t.Errorf("Title(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestTitleDoesNotKeepTheDocument(t *testing.T) {
	inUse := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	before := inUse()
	titles := make([]string, 20)
	for i := range titles {
		titles[i] = Title("title\n" + strings.Repeat("x", 1<<20))
	}
	if after := inUse(); after > before+4<<20 {
		t.Errorf("20 short titles keep %d MiB in memory", (after-before)>>20)
	}
	runtime.KeepAlive(titles)
}

func FuzzReverse(f *testing.F) {
	f.Add("hello")
	f.Add("日本語 é")
	f.Add("a\xffb")
	f.Add("\xe6\x97")         // the beginning of a character
	f.Add("\xef\xbf\xbd\xff") // a real U+FFFD, and an invalid byte
	f.Fuzz(func(t *testing.T, s string) {
		r := Reverse(s)
		if utf8.ValidString(s) {
			want := []rune(s)
			slices.Reverse(want)
			if r != string(want) {
				t.Errorf("Reverse(%q) = %q; want %q", s, r, string(want))
			}
			if back := Reverse(r); back != s {
				t.Errorf("Reverse(Reverse(%q)) = %q", s, back)
			}
		}
		if len(r) != len(s) {
			t.Errorf("Reverse(%q) = %q, with %d bytes instead of %d", s, r, len(r), len(s))
		}
	})
}

func TestReverseKeepsInvalidBytes(t *testing.T) {
	for in, want := range map[string]string{"a\xffb": "b\xffa", "\xffé": "é\xff"} {
		if got := Reverse(in); got != want || Reverse(got) != in {
			t.Errorf("Reverse(%q) = %q; want %q, and back", in, got, want)
		}
	}
}

func TestLabel(t *testing.T) {
	if size := unsafe.Sizeof(Label{}); size != unsafe.Sizeof(uintptr(0)) {
		t.Errorf("a Label has %d bytes; want the size of a pointer", size)
	}
	a, b, c := NewLabel("Norway"), NewLabel(strings.Clone("Norway")), NewLabel("Sweden")
	if a != b || a == c {
		t.Errorf("Norway == Norway: %v, Norway == Sweden: %v; want true, false", a == b, a == c)
	}
	if a.String() != "Norway" || c.String() != "Sweden" {
		t.Errorf("texts: %q, %q", a, c)
	}
	if zero := (Label{}); zero.String() != "" || NewLabel("") != zero {
		t.Errorf("the zero Label has the text %q, or differs from NewLabel(\"\")", zero)
	}
}
