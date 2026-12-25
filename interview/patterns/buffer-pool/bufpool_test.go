package bufpool

import (
	"bytes"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
)

func TestResultsAreSeparate(t *testing.T) {
	var p Pool
	var results [][]byte
	for i := range 100 {
		b, err := p.Build(func(b *bytes.Buffer) error {
			if b.Len() != 0 {
				t.Errorf("the buffer has %q in it", b)
			}
			fmt.Fprintf(b, "result %d", i)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, b)
	}
	for i, b := range results {
		if want := fmt.Sprintf("result %d", i); string(b) != want {
			t.Fatalf("result %d has become %q", i, b)
		}
	}
}

func TestErrorsAndPanics(t *testing.T) {
	var p Pool
	broken := errors.New("broken")
	for range 20 {
		if b, err := p.Build(func(b *bytes.Buffer) error { b.WriteString("half"); return broken }); b != nil || !errors.Is(err, broken) {
			t.Errorf("Build = %q, %v; want nil and the error", b, err)
		}
		var kept *bytes.Buffer
		func() {
			defer func() {
				if recover() != "boom" {
					t.Error("the panic is gone")
				}
			}()
			_, _ = p.Build(func(b *bytes.Buffer) error { kept = b; b.WriteString("half"); panic("boom") })
		}()
		got, _ := p.Build(func(b *bytes.Buffer) error {
			b.WriteString("whole")
			if b == kept { // a function that has panicked may still have it
				t.Error("the buffer of a call that panicked is used again")
			}
			return nil
		})
		if string(got) != "whole" {
			t.Errorf("Build = %q; want whole", got)
		}
	}
}

func TestAllocations(t *testing.T) {
	if raceEnabled() {
		t.Skip("with the race detector, sync.Pool throws some buffers away on purpose")
	}
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	var p Pool
	text := strings.Repeat("x", 10_000)
	write := func(b *bytes.Buffer) error { b.WriteString(text); return nil }
	if n := testing.AllocsPerRun(100, func() { _, _ = p.Build(write) }); n > 1 {
		t.Errorf("Build allocates %v times; want once, for the result", n)
	}
}

func TestLargeBuffersAreNotKept(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	var p Pool
	for range 50 {
		_, _ = p.Build(func(b *bytes.Buffer) error { b.Write(make([]byte, 2*MaxKept)); return nil })
		_, _ = p.Build(func(b *bytes.Buffer) error {
			if b.Cap() > MaxKept {
				t.Fatalf("a buffer with a capacity of %d is used again; the limit is %d", b.Cap(), MaxKept)
			}
			return nil
		})
	}
}

func TestConcurrentUse(t *testing.T) {
	var p Pool
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			want := strings.Repeat(string(rune('a'+g)), 1000)
			for range 500 {
				got, _ := p.Build(func(b *bytes.Buffer) error {
					for _, c := range []byte(want) {
						b.WriteByte(c)
					}
					return nil
				})
				if string(got) != want {
					t.Errorf("a result of client %d has something else in it", g)
					return
				}
			}
		})
	}
	wg.Wait()
}

// raceEnabled finds out whether the race detector is on.
func raceEnabled() bool {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return false
	}
	for _, s := range info.Settings {
		if s.Key == "-race" {
			return s.Value == "true"
		}
	}
	return false
}
