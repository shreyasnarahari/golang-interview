package drill

import (
	"encoding/binary"
	"slices"
	"testing"
	"unsafe"
)

// The race detector turns on checkptr, which ends the process at some of the conversions that
// are not allowed. So run these tests with -race, as the grader does. See the quiz for what it
// does not notice.

func TestString(t *testing.T) {
	b := []byte("hello")
	s := String(b)
	if s != "hello" || unsafe.StringData(s) != &b[0] {
		t.Errorf("String = %q; want hello, in the same memory", s)
	}
	if String(nil) != "" || String([]byte{}) != "" || String(b[5:]) != "" {
		t.Error("String of nothing is not empty")
	}
	if n := testing.AllocsPerRun(100, func() { s = String(b) }); n > 0 {
		t.Errorf("String allocates %v times", n)
	}
}

func TestBytes(t *testing.T) {
	s := "hello, world"
	b := Bytes(s[:5])
	if string(b) != "hello" || &b[0] != unsafe.StringData(s) || cap(b) != 5 {
		t.Errorf("Bytes = %q with capacity %d; want hello in the same memory, with capacity 5", b, cap(b))
	}
	if b := Bytes(""); len(b) != 0 {
		t.Errorf("Bytes of nothing = %v", b)
	}
}

func TestUint32s(t *testing.T) {
	words := make([]uint32, 5) // so that the memory is aligned
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 20)
	for i := range words {
		binary.NativeEndian.PutUint32(raw[4*i:], uint32(i)*0x01020304)
	}
	got, ok := Uint32s(raw[4:16])
	if !ok || !slices.Equal(got, words[1:4]) || &got[0] != &words[1] || cap(got) != 3 {
		t.Errorf("Uint32s = %x, %t with capacity %d; want %x in the same memory, with capacity 3", got, ok, cap(got), words[1:4])
	}
	for _, tt := range []struct {
		from, to int
		ok       bool
	}{{0, 0, true}, {0, 20, true}, {0, 3, false}, {0, 19, false}, {1, 5, false}, {2, 18, false}, {3, 19, false}} {
		got, ok := Uint32s(raw[tt.from:tt.to])
		if ok != tt.ok || !ok && got != nil {
			t.Errorf("Uint32s of the bytes %d to %d = %v, %t; want %t", tt.from, tt.to, got, ok, tt.ok)
		}
	}
	if got, ok := Uint32s(nil); !ok || len(got) != 0 {
		t.Errorf("Uint32s(nil) = %v, %t; want nothing, true", got, ok)
	}
}

func TestPayload(t *testing.T) {
	memory := make([]uint32, 8) // 32 bytes, aligned
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&memory[0])), 32)
	h := (*Header)(unsafe.Pointer(&memory[0]))
	start := int(unsafe.Offsetof(h.Data))
	for i := range raw[start:] {
		raw[start+i] = byte('a' + i)
	}
	for _, n := range []int{0, 1, 5, 32 - start} {
		h.Length = uint32(n)
		got := Payload(h, 32)
		if got == nil || !slices.Equal(got, raw[start:start+n]) || cap(got) != n {
			t.Errorf("Length %d: Payload = %q with capacity %d; want %q", n, got, cap(got), raw[start:start+n])
		}
	}
	for _, tt := range []struct {
		length uint32
		size   uintptr
	}{{uint32(33 - start), 32}, {1 << 31, 32}, {1<<32 - 1, 32}, {1, uintptr(start)}, {0, 4}, {0, 0}} {
		h.Length = tt.length
		if got := Payload(h, tt.size); got != nil {
			t.Errorf("Length %d in %d bytes: there are %d bytes; want nil", tt.length, tt.size, len(got))
		}
	}
}
