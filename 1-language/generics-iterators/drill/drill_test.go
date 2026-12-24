package drill

import (
	"errors"
	"io"
	"iter"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

// naturals yields 0, 1, 2 and so on, and remembers how it ended.
type naturals struct {
	asked int
	ended bool
}

func (n *naturals) all() iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() { n.ended = true }()
		for i := 0; ; i++ {
			n.asked++
			if !yield(i) {
				return
			}
		}
	}
}

func TestTake(t *testing.T) {
	for _, n := range []int{0, 1, 3} {
		src := new(naturals)
		seq := Take(src.all(), n)
		for range 2 { // the same iterator, twice
			src.asked = 0
			var got []int
			for v := range seq {
				got = append(got, v)
			}
			if want := []int{0, 1, 2}[:n]; !slices.Equal(got, want) || src.asked != n {
				t.Errorf("Take(%d) = %v after asking for %d values; want %v", n, got, src.asked, want)
			}
		}
	}
	if got := slices.Collect(Take(slices.Values([]int{1, 2}), 5)); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("Take(5) of two values = %v", got)
	}
	for v := range Take(new(naturals).all(), 5) {
		if v == 2 {
			break
		}
	}
}

type file struct {
	io.Reader
	closed   *int
	closeErr error
}

func (f file) Close() error { *f.closed++; return f.closeErr }

func TestLines(t *testing.T) {
	opened, closed := 0, 0
	seq := Lines(func() (io.ReadCloser, error) {
		opened++
		return file{strings.NewReader("a\nb\n\nc"), &closed, nil}, nil
	})
	if opened != 0 {
		t.Error("the file was opened before the loop began")
	}
	read := func(stop func(string) bool) (got []string) {
		for line, err := range seq {
			if err != nil {
				t.Errorf("error %v", err)
			}
			if got = append(got, line); stop(line) {
				break
			}
		}
		return got
	}
	if got := read(func(string) bool { return false }); !slices.Equal(got, []string{"a", "b", "", "c"}) {
		t.Errorf("lines = %q; want a, b, an empty one and c", got)
	}
	if opened != 1 || closed != 1 {
		t.Errorf("after a whole loop: opened %d times, closed %d times; want 1 and 1", opened, closed)
	}
	if got := read(func(l string) bool { return l == "b" }); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("lines until b = %q", got)
	}
	if opened != 2 || closed != 2 {
		t.Errorf("after a break: opened %d times, closed %d times; want 2 and 2", opened, closed)
	}
	func() {
		defer func() { _ = recover() }()
		read(func(string) bool { panic("in the body of the loop") })
	}()
	if opened != 3 || closed != 3 {
		t.Errorf("after a panic: opened %d times, closed %d times; want 3 and 3", opened, closed)
	}
}

func TestLinesReportsErrors(t *testing.T) {
	broken := errors.New("broken")
	closed := 0
	for name, open := range map[string]func() (io.ReadCloser, error){
		"open": func() (io.ReadCloser, error) { return nil, broken },
		"read": func() (io.ReadCloser, error) {
			return file{io.MultiReader(strings.NewReader("a\n"), iotest.ErrReader(broken)), &closed, nil}, nil
		},
		"close": func() (io.ReadCloser, error) { return file{strings.NewReader("a\n"), &closed, broken}, nil },
	} {
		n := 0
		var last error
		for line, err := range Lines(open) {
			n++
			if last != nil {
				t.Errorf("%s: something came after the error", name)
			}
			if last = err; err != nil && line != "" {
				t.Errorf("%s: the error came with the line %q", name, line)
			}
		}
		if last != broken || name != "open" && n != 2 {
			t.Errorf("%s: %d pairs, and the last error is %v; want %v", name, n, last, broken)
		}
	}
	if closed != 2 {
		t.Errorf("two files were opened and %d closed", closed)
	}
}

func TestZip(t *testing.T) {
	pairs := func(a, b iter.Seq[int]) (n int) {
		for x, y := range Zip(a, b) {
			if x != y {
				t.Errorf("a pair of %d and %d", x, y)
			}
			if n++; n == 5 {
				break
			}
		}
		return n
	}
	short := slices.Values([]int{0, 1, 2})
	a, b := new(naturals), new(naturals)
	if n := pairs(a.all(), b.all()); n != 5 || !a.ended || !b.ended {
		t.Errorf("after a break: %d pairs, the sides have ended: %v, %v; want 5, true, true", n, a.ended, b.ended)
	}
	a, b = new(naturals), new(naturals)
	if n := pairs(a.all(), short); n != 3 || !a.ended {
		t.Errorf("a short right side: %d pairs, the left side has ended: %v; want 3, true", n, a.ended)
	}
	if n := pairs(short, b.all()); n != 3 || !b.ended {
		t.Errorf("a short left side: %d pairs, the right side has ended: %v; want 3, true", n, b.ended)
	}
}
