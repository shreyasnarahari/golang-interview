package sortkey

import (
	"bytes"
	"cmp"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// samples has values of each type in ascending order.
var samples = []any{
	nil, false, true,
	int64(math.MinInt64), int64(-256), int64(-1), int64(0), int64(1), int64(255), int64(256), int64(math.MaxInt64),
	math.Inf(-1), -math.MaxFloat64, -1.5, -math.SmallestNonzeroFloat64, 0.0, math.SmallestNonzeroFloat64, 1.5, 1.5000001, math.Inf(1),
	"", "\x00", "\x00\x00", "\x00\x01", "\x00\xff", "\x01", "a", "a\x00", "a\x00b", "a\x01", "aa", "ab", "b", "\xff", "\xff\x00", "\xff\xff",
}

func TestOrderOfSingleValues(t *testing.T) {
	for i, a := range samples {
		for j, b := range samples {
			if got := bytes.Compare(Encode(a), Encode(b)); got != cmp.Compare(i, j) {
				t.Errorf("%#v against %#v: the keys compare as %d; want %d", a, b, got, cmp.Compare(i, j))
			}
		}
	}
	if !bytes.Equal(Encode(math.Copysign(0, -1)), Encode(0.0)) {
		t.Error("-0 and 0 have different keys")
	}
}

func tuple(rng *rand.Rand) (indexes []int, values []any) {
	for range rng.IntN(4) {
		i := rng.IntN(len(samples))
		indexes, values = append(indexes, i), append(values, samples[i])
	}
	return indexes, values
}

func TestOrderOfTuples(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 100_000 {
		ia, a := tuple(rng)
		ib, b := tuple(rng)
		if rng.IntN(2) == 0 && len(ia) > 0 { // often with a common beginning
			ib, b = append(slices.Clone(ia), ib...), append(slices.Clone(a), b...)
		}
		ka, kb := Encode(a...), Encode(b...)
		if got, want := bytes.Compare(ka, kb), slices.Compare(ia, ib); got != want {
			t.Fatalf("%#v against %#v: the keys compare as %d; want %d", a, b, got, want)
		}
		if got, want := bytes.HasPrefix(kb, ka), len(ia) <= len(ib) && slices.Equal(ia, ib[:len(ia)]); got != want {
			t.Fatalf("the key of %#v is the beginning of the one of %#v: %t; want %t", a, b, got, want)
		}
	}
}

func TestDecode(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 10_000 {
		_, want := tuple(rng)
		got, err := Decode(Encode(want...))
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("Decode(Encode(%#v)) = %#v, %v", want, got, err)
		}
	}
	for _, v := range samples { // one byte is wrong
		key := Encode(v)
		for i := range key {
			for b := range 256 {
				bad := bytes.Clone(key)
				bad[i] = byte(b)
				if got, err := Decode(bad); err == nil && (slices.ContainsFunc(got, isNaN) || !bytes.Equal(Encode(got...), bad)) {
					t.Fatalf("Decode of %q = %#v, and Encode never makes this key", bad, got)
				}
			}
		}
	}
	good := Encode("a\x00b", int64(7), 1.5, nil, true)
	for n := range len(good) {
		if got, err := Decode(good[:n]); err == nil && !bytes.Equal(Encode(got...), good[:n]) {
			t.Errorf("Decode of %q = %#v, and no error", good[:n], got)
		}
	}
}

func isNaN(v any) bool {
	f, ok := v.(float64)
	return ok && math.IsNaN(f)
}

func FuzzDecode(f *testing.F) {
	f.Add(Encode("a\x00", int64(-1), 2.5, true, nil))
	f.Add([]byte("\xff\x00\x05"))
	f.Fuzz(func(t *testing.T, key []byte) {
		values, err := Decode(key)
		if err != nil {
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("Decode = %v; want ErrInvalid", err)
			}
			return
		}
		if again := Encode(values...); !bytes.Equal(again, key) {
			t.Errorf("%q is accepted, but it is not what Encode makes of %#v: %q", key, values, again)
		}
	})
}

func TestRefusedValues(t *testing.T) {
	for _, v := range []any{math.NaN(), 7, []byte("x"), struct{}{}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Encode(%#v) does not panic", v)
				}
			}()
			Encode(v)
		}()
	}
}
