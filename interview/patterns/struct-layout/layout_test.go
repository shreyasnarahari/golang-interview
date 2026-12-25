package layout

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

func of[T any](name string) Field {
	t := reflect.TypeFor[T]()
	return Field{name, t.Size(), uintptr(t.Align())}
}

// fieldsOf describes a real struct, and what the compiler has made of it.
func fieldsOf(v any) (fields []Field, offsets []uintptr, size uintptr) {
	t := reflect.TypeOf(v)
	for f := range t.Fields() {
		fields = append(fields, Field{f.Name, f.Type.Size(), uintptr(f.Type.Align())})
		offsets = append(offsets, f.Offset)
	}
	return fields, offsets, t.Size()
}

func TestTheCompilerAgrees(t *testing.T) {
	for _, v := range []any{
		struct{}{},
		struct{ A bool }{},
		struct {
			A bool
			B int64
			C bool
		}{},
		struct {
			A    int64
			B    int32
			C    uint16
			D, E bool
		}{},
		struct {
			A bool
			B string
			C uint16
			D []int
			E uint32
		}{},
		struct {
			A int32
			B struct{} // at the end, and so not for free
		}{},
		struct {
			B struct{}
			A int32
		}{},
		struct {
			A int64
			B [0]int64
		}{},
		struct{ A, B struct{} }{},
		struct {
			A byte
			B [7]byte
			C [3]uint16
			D any
		}{},
	} {
		fields, wantOffsets, wantSize := fieldsOf(v)
		offsets, size := Offsets(fields)
		if !slices.Equal(offsets, wantOffsets) || size != wantSize {
			t.Errorf("%T: Offsets = %v, %d; the compiler says %v, %d", v, offsets, size, wantOffsets, wantSize)
		}
	}
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("not a 64-bit machine")
	}
}

func TestPack(t *testing.T) {
	fields := []Field{of[bool]("active"), of[string]("name"), of[bool]("admin"), of[int32]("age"), of[int64]("id"), of[uint16]("flags")}
	before := slices.Clone(fields)
	_, old := Offsets(fields)
	packed := Pack(fields)
	if _, size := Offsets(packed); old != 48 || size != 32 {
		t.Errorf("the size goes from %d to %d; want 48 to 32", old, size)
	}
	if !slices.Equal(fields, before) {
		t.Error("Pack has changed its argument")
	}
	same := []Field{of[int32]("a"), of[int32]("b"), of[int32]("c")}
	if got := Pack(same); !slices.Equal(got, same) {
		t.Errorf("Pack has changed the order of equal fields: %v", got)
	}
	if got := Pack(nil); len(got) != 0 {
		t.Errorf("Pack of nothing = %v", got)
	}
}

// smallest tries all orders.
func smallest(fields []Field) uintptr {
	best := ^uintptr(0)
	var try func(k int)
	try = func(k int) {
		if k == len(fields) {
			_, size := Offsets(fields)
			best = min(best, size)
			return
		}
		for i := k; i < len(fields); i++ {
			fields[k], fields[i] = fields[i], fields[k]
			try(k + 1)
			fields[k], fields[i] = fields[i], fields[k]
		}
	}
	try(0)
	return best
}

func TestPackIsOptimal(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	kinds := []Field{of[bool](""), of[uint16](""), of[int32](""), of[int64](""), of[string](""), of[[3]byte](""), of[[3]uint16](""), of[[5]uint32](""), of[struct{}](""), of[[0]int64]("")}
	for range 1500 {
		var fields []Field
		for i := range rng.IntN(7) {
			f := kinds[rng.IntN(len(kinds))]
			f.Name = string(rune('a' + i))
			fields = append(fields, f)
		}
		packed := Pack(fields)
		_, size := Offsets(packed)
		if want := smallest(slices.Clone(fields)); size != want {
			t.Fatalf("Pack(%v) = %v with %d bytes; %d are possible", fields, packed, size, want)
		}
		byName := func(a, b Field) int { return int(a.Name[0]) - int(b.Name[0]) }
		if back := slices.SortedFunc(slices.Values(packed), byName); !slices.Equal(back, fields) {
			t.Fatalf("Pack(%v) = %v; some fields are missing or new", fields, packed)
		}
	}
}
