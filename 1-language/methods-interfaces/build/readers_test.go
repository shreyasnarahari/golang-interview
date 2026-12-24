package readers

import (
	"bytes"
	"errors"
	"hash/crc32"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

const text = "The quick brown fox jumps over the lazy dog"

var sum = crc32.ChecksumIEEE([]byte(text))

// sources returns the same input from readers that behave in all the ways that the
// contract allows.
func sources(s string) map[string]io.Reader {
	return map[string]io.Reader{
		"plain":            strings.NewReader(s),
		"one byte":         iotest.OneByteReader(strings.NewReader(s)),
		"half":             iotest.HalfReader(strings.NewReader(s)),
		"EOF with data":    iotest.DataErrReader(strings.NewReader(s)),
		"empty reads":      &hesitant{r: strings.NewReader(s)},
		"without WriterTo": struct{ io.Reader }{strings.NewReader(s)},
	}
}

// hesitant returns 0, nil every second time, which is allowed and discouraged.
type hesitant struct {
	r io.Reader
	n int
}

func (h *hesitant) Read(p []byte) (int, error) {
	if h.n++; h.n%2 == 0 {
		return 0, nil
	}
	return h.r.Read(p)
}

// all combines the three wrappers.
func all(r io.Reader, c *Counter) io.Reader {
	return Verify(MaxBytes(Count(r, c), int64(len(text))), sum)
}

func Test1And2TheContractOfReader(t *testing.T) {
	for name, r := range sources(text) {
		if name == "empty reads" {
			continue // TestReader does not accept them
		}
		if err := iotest.TestReader(all(r, new(Counter)), []byte(text)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, r := range sources(text) {
		got, err := io.ReadAll(all(r, new(Counter)))
		if string(got) != text || err != nil {
			t.Errorf("%s: read %q, %v", name, got, err)
		}
	}
}

func Test1ErrorsArePassedOn(t *testing.T) {
	broken := errors.New("broken")
	for name, wrap := range map[string]func(io.Reader) io.Reader{
		"MaxBytes": func(r io.Reader) io.Reader { return MaxBytes(r, 100) },
		"Count":    func(r io.Reader) io.Reader { return Count(r, new(Counter)) },
		"Verify":   func(r io.Reader) io.Reader { return Verify(r, sum) },
	} {
		// The last bytes come together with the error.
		r := wrap(iotest.DataErrReader(io.MultiReader(strings.NewReader("abc"), iotest.ErrReader(broken))))
		if got, err := io.ReadAll(r); string(got) != "abc" || err != broken {
			t.Errorf("%s: read %q, %v; want abc and the error itself", name, got, err)
		}
	}
}

func Test3MaxBytes(t *testing.T) {
	for _, tt := range []struct {
		in    string
		limit int64
		want  string
		err   error
	}{
		{"hello", 6, "hello", nil},
		{"hello", 5, "hello", nil},
		{"hello", 4, "hell", ErrTooLong},
		{"hello", 0, "", ErrTooLong},
		{"", 0, "", nil},
	} {
		for name, r := range sources(tt.in) {
			m := MaxBytes(r, tt.limit)
			got, err := io.ReadAll(m)
			if string(got) != tt.want || err != tt.err {
				t.Errorf("%s: %q with the limit %d gives %q, %v; want %q, %v", name, tt.in, tt.limit, got, err, tt.want, tt.err)
			}
			if tt.err != nil {
				if n, err := m.Read(make([]byte, 5)); n != 0 || err != tt.err {
					t.Errorf("%s: another Read gives %d, %v; want 0 and the same error", name, n, err)
				}
			}
		}
	}
	if n, err := MaxBytes(strings.NewReader("abc"), 1<<62).Read(make([]byte, 2)); n != 2 || err != nil {
		t.Errorf("with a huge limit: %d, %v; want 2, nil", n, err)
	}
}

func Test4Count(t *testing.T) {
	for name, r := range sources(text) {
		var c Counter
		cr := Count(r, &c)
		buf := make([]byte, 10)
		total := 0
		for {
			n, err := cr.Read(buf)
			if total += n; c.N != int64(total) {
				t.Fatalf("%s: N = %d after %d bytes", name, c.N, total)
			}
			if err != nil {
				break
			}
		}
		if total != len(text) {
			t.Errorf("%s: %d bytes; want %d", name, total, len(text))
		}
	}
}

func Test5Verify(t *testing.T) {
	for name, r := range sources(text) {
		got, err := io.ReadAll(Verify(r, sum+1))
		if string(got) != text || err != ErrChecksum {
			t.Errorf("%s: a wrong checksum gives %q, %v; want everything and ErrChecksum", name, got, err)
		}
	}
	if _, err := io.ReadAll(Verify(strings.NewReader(""), 0)); err != nil {
		t.Errorf("empty input with the checksum 0: %v; want nil", err)
	}
}

func Test6WriterTo(t *testing.T) {
	var c Counter
	r := Count(strings.NewReader(text), &c)
	if _, ok := r.(io.WriterTo); !ok {
		t.Fatal("Count hides the WriteTo of a strings.Reader")
	}
	var out bytes.Buffer
	if n, err := io.Copy(&out, r); n != int64(len(text)) || err != nil || out.String() != text || c.N != n {
		t.Errorf("io.Copy = %d, %v; N = %d; want %d for both", n, err, c.N, len(text))
	}
	if _, ok := Count(struct{ io.Reader }{strings.NewReader(text)}, &c).(io.WriterTo); ok {
		t.Error("Count claims a WriteTo that the reader below does not have")
	}
}
