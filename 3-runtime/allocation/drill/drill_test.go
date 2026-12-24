package drill

import (
	"bytes"
	"runtime"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func TestSampleSize(t *testing.T) {
	if size := unsafe.Sizeof(Sample{}); size > 24 {
		t.Errorf("a Sample has %d bytes; want at most 24", size)
	}
	s := Sample{Valid: true, Time: 1, Kind: 2, Value: 3, Sensor: 4, Flags: 5} // the names and types
	if !s.Valid || s.Time != int64(1) || s.Kind != uint8(2) || s.Value != float64(3) || s.Sensor != uint32(4) || s.Flags != uint16(5) {
		t.Error("a field has changed")
	}
}

func TestWithBufferStartsEmpty(t *testing.T) {
	for range 100 {
		got := WithBuffer(func(b *bytes.Buffer) {
			if b.Len() != 0 {
				t.Errorf("the buffer still has %q in it", b.String())
			}
			b.WriteString("hello")
		})
		if string(got) != "hello" {
			t.Fatalf("result = %q; want hello", got)
		}
	}
}

func TestResultsDoNotChangeLater(t *testing.T) {
	first := WithBuffer(func(b *bytes.Buffer) { b.WriteString("first") })
	for range 100 {
		WithBuffer(func(b *bytes.Buffer) { b.WriteString("XXXXXXXXXX") })
	}
	if string(first) != "first" {
		t.Errorf("an old result is now %q", first)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			want := strings.Repeat(string(rune('a'+i)), 100)
			for range 500 {
				if got := WithBuffer(func(b *bytes.Buffer) { b.WriteString(want) }); string(got) != want {
					t.Errorf("another caller wrote into this buffer: %q", got)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestOnlyTheResultIsAllocated(t *testing.T) {
	text := strings.Repeat("x", 30_000)
	write := func(b *bytes.Buffer) { b.WriteString(text) }
	WithBuffer(write)
	if n := testing.AllocsPerRun(200, func() { WithBuffer(write) }); n > 1 {
		t.Errorf("%v allocations for each call; want 1, the result", n)
	}
}

func TestLargeBuffersAreNotKept(t *testing.T) {
	old := runtime.GOMAXPROCS(1) // a pool has one part for each P
	defer runtime.GOMAXPROCS(old)
	for range 20 {
		WithBuffer(func(b *bytes.Buffer) { b.Grow(1 << 20); b.WriteString("x") })
		WithBuffer(func(b *bytes.Buffer) {
			if b.Cap() > 256<<10 {
				t.Fatalf("a small request got a buffer of %d KiB", b.Cap()>>10)
			}
		})
	}
}

func TestAPanicLeavesNoTrace(t *testing.T) {
	var leaked *bytes.Buffer
	func() {
		defer func() { _ = recover() }()
		WithBuffer(func(b *bytes.Buffer) { leaked = b; panic("stop") })
	}()
	for range 20 {
		WithBuffer(func(b *bytes.Buffer) {
			if b == leaked {
				t.Fatal("the buffer of a function that panicked was used again")
			}
		})
	}
}
