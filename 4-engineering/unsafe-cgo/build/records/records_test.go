package records

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

type record struct {
	name   string
	values []float64
}

var samples = []record{
	{"temperature", []float64{21.5, -3, math.Inf(1)}},
	{"", nil},
	{"12345678", []float64{0}},
	{"höhe\x00", slices.Repeat([]float64{1.25}, 1000)},
}

func encode(records []record) (buf []byte) {
	for _, r := range records {
		buf = Append(buf, r.name, r.values)
	}
	return buf
}

// at returns a copy of b whose address is n bytes behind a multiple of 8. There is nothing
// behind it, so that -race and -asan notice a read that goes too far.
func at(b []byte, n int) []byte {
	memory := make([]uint64, (len(b)+n+7)/8+1)
	all := unsafe.Slice((*byte)(unsafe.Pointer(&memory[0])), 8*len(memory))
	return all[n : n+copy(all[n:], b) : n+len(b)]
}

func readAll(buf []byte) (records []record, err error) {
	r := NewReader(buf)
	for {
		rec, err := r.Next()
		if errors.Is(err, io.EOF) {
			return records, nil
		}
		if err != nil {
			return records, err
		}
		var values []float64
		rec.Values(func(v []float64) {
			if len(v) > 0 && uintptr(unsafe.Pointer(&v[0]))%unsafe.Alignof(v[0]) != 0 {
				err = errors.New("Values passes on numbers at an address where none can be") // checkptr is silent
			}
			values = slices.Clone(v)
		})
		if err != nil {
			return records, err
		}
		if rec.Len() != len(values) {
			return records, errors.New("Len does not fit Values")
		}
		records = append(records, record{rec.Name(), values})
	}
}

func same(a, b []record) bool {
	return slices.EqualFunc(a, b, func(x, y record) bool {
		return x.name == y.name && slices.EqualFunc(x.values, y.values, func(v, w float64) bool {
			return math.Float64bits(v) == math.Float64bits(w)
		})
	})
}

// Invariant 2.
func TestAtEveryAddress(t *testing.T) {
	buf := encode(samples)
	for n := range 8 {
		got, err := readAll(at(buf, n))
		if err != nil || !same(got, samples) {
			t.Errorf("a buffer %d bytes behind a multiple of 8: %.200v, %v", n, got, err)
		}
	}
}

// The format is fixed, whatever machine writes it.
func TestFormat(t *testing.T) {
	got := Append(nil, "ab", []float64{1, -2})
	want := []byte("\x02\x00\x00\x00\x02\x00\x00\x00ab\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\xf0\x3f\x00\x00\x00\x00\x00\x00\x00\xc0")
	if !bytes.Equal(got, want) {
		t.Errorf("Append = %q; want %q", got, want)
	}
}

// Invariant 1.
func TestInvalidBuffers(t *testing.T) {
	good := Append(nil, "abc", []float64{1, 2})
	header := func(size, count uint32, rest int) []byte {
		b := binary.LittleEndian.AppendUint32(nil, size)
		return append(binary.LittleEndian.AppendUint32(b, count), make([]byte, rest)...)
	}
	bad := map[string][]byte{
		"name too long":       header(9, 0, 8),
		"too many values":     header(0, 2, 8),
		"huge name":           header(math.MaxUint32, 0, 64),
		"huge count":          header(0, math.MaxUint32, 64),
		"8 * count overflows": header(0, 1<<29, 64), // in 32 bits
		"both huge":           header(math.MaxUint32, math.MaxUint32, 64),
		"no zeros after name": []byte("\x01\x00\x00\x00\x00\x00\x00\x00ab\x00\x00\x00\x00\x00\x00"),
	}
	for n := 1; n < len(good); n++ {
		bad["cut off"+strings.Repeat(".", n)] = good[:n]
	}
	for name, b := range bad {
		for _, first := range []int{0, 1} { // alone, and behind a good one
			r := NewReader(at(append(encode(samples[:first]), b...), 0))
			for range first {
				if _, err := r.Next(); err != nil {
					t.Fatalf("%s: the good record: %v", name, err)
				}
			}
			for range 2 {
				if _, err := r.Next(); !errors.Is(err, ErrFormat) {
					t.Errorf("%s: Next = %v; want ErrFormat, each time", name, err)
				}
			}
		}
	}
	if _, err := NewReader(nil).Next(); !errors.Is(err, io.EOF) {
		t.Errorf("an empty buffer: %v; want io.EOF", err)
	}
}

// Invariant 3.
func TestValuesAreNotCopied(t *testing.T) {
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("a big-endian machine")
	}
	buf := at(Append(nil, "x", make([]float64, 100_000)), 0)
	r := NewReader(buf)
	rec, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	var first *float64
	use := func(v []float64) { first = &v[0] }
	if n := testing.AllocsPerRun(10, func() { rec.Values(use) }); n > 0 {
		t.Errorf("Values allocates %v times", n)
	}
	if unsafe.Pointer(first) != unsafe.Pointer(&buf[16]) {
		t.Error("Values passes on a copy")
	}
}

// Invariant 4. The buffer is used again for something else, as a server does it.
func TestNothingOutlivesTheBuffer(t *testing.T) {
	buf := at(encode(samples), 0)
	r := NewReader(buf)
	rec, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	name := rec.Name()
	rec.Values(func(v []float64) {
		if cap(v) != len(v) {
			t.Errorf("the values have the capacity %d; want %d", cap(v), len(v))
		}
		_ = append(v, 99) // must not get into the next record
	})
	if got, err := readAll(buf); err != nil || !same(got, samples) {
		t.Errorf("after an append to the values, the buffer has changed: %v", err)
	}
	r.Close()
	for i := range buf {
		buf[i] = 'X'
	}
	if name != "temperature" {
		t.Errorf("the name has become %q", name)
	}
}

// Invariant 5.
func TestUseAfterClose(t *testing.T) {
	r := NewReader(at(encode(samples), 0))
	rec, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	r.Close()
	for name, f := range map[string]func(){
		"Next": func() { _, _ = r.Next() }, "Name": func() { rec.Name() }, "Len": func() { rec.Len() },
		"Values": func() { rec.Values(func([]float64) { t.Error("Values passes something on after Close") }) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s works after Close; want a panic", name)
				}
			}()
			f()
		}()
	}
}

// Run it with -race, which turns on checkptr, and with -asan, which notices reads behind the
// end of an object:
//
//	go test -race -fuzz=FuzzReader ./4-engineering/unsafe-cgo/build/records
//	go test -asan -fuzz=FuzzReader ./4-engineering/unsafe-cgo/build/records
func FuzzReader(f *testing.F) {
	f.Add(encode(samples[:3]), 0)
	f.Add([]byte("\xff\xff\xff\xff\xff\xff\xff\xff"), 3)
	f.Fuzz(func(t *testing.T, b []byte, n int) {
		buf := at(b, n&7)
		records, err := readAll(buf)
		if err != nil {
			return
		}
		if again := encode(records); !bytes.Equal(again, b) {
			t.Errorf("%q is valid, and encoded again it is %q", b, again)
		}
	})
}

var sink float64

// BenchmarkSum adds up all values, once with what Values passes on, and once with the
// ordinary way. It decides whether unsafe is worth it. For 16 values it may not be.
func BenchmarkSum(b *testing.B) {
	for _, n := range []int{16, 1024, 65536} {
		buf := at(Append(nil, "x", slices.Repeat([]float64{1}, n)), 0)
		rec, err := NewReader(buf).Next()
		if err != nil {
			b.Fatal(err)
		}
		size := map[int]string{16: "16", 1024: "1k", 65536: "64k"}[n]
		sum := func(v []float64) {
			for _, x := range v {
				sink += x
			}
		}
		b.Run("view/"+size, func(b *testing.B) {
			b.SetBytes(int64(8 * n))
			for b.Loop() {
				rec.Values(sum)
			}
		})
		b.Run("decode/"+size, func(b *testing.B) { // copies all of them first
			b.SetBytes(int64(8 * n))
			values := make([]float64, n)
			for b.Loop() {
				for i := range values {
					values[i] = math.Float64frombits(binary.LittleEndian.Uint64(buf[16+8*i:]))
				}
				sum(values)
			}
		})
		b.Run("each/"+size, func(b *testing.B) { // decodes one at a time, and copies nothing
			b.SetBytes(int64(8 * n))
			data := buf[16:]
			for b.Loop() {
				for i := 0; i+8 <= len(data); i += 8 {
					sink += math.Float64frombits(binary.LittleEndian.Uint64(data[i:]))
				}
			}
		})
	}
}
