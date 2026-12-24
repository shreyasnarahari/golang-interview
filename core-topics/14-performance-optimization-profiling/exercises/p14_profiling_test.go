package exercises

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
)

// recorder keeps the data of each Write call apart.
type recorder struct {
	mu     sync.Mutex
	writes []string
}

func (r *recorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.writes = append(r.writes, string(p))
	return len(p), nil
}

func TestWriteLog(t *testing.T) {
	var r recorder
	long := strings.Repeat("x", 10_000)
	for _, line := range [][2]string{{"INFO", "Server started"}, {"DEBUG", long}, {"E", "short"}, {"", ""}} {
		if err := WriteLog(&r, line[0], line[1]); err != nil {
			t.Fatalf("WriteLog: %v", err)
		}
	}
	want := []string{"INFO: Server started\n", "DEBUG: " + long + "\n", "E: short\n", ": \n"}
	if !slices.Equal(r.writes, want) {
		t.Errorf("Write calls = %.80q; want %.80q", r.writes, want)
	}
}

func TestWriteLogDoesNotAllocate(t *testing.T) {
	// AllocsPerRun rounds down. That matters here: under -race, sync.Pool drops
	// a quarter of what it is given, on purpose, so some calls do allocate. The
	// line is tiny so that such a call makes two allocations at most, and the
	// average stays below one. Without reuse, every call makes at least one.
	prefix, msg := "E", "x"
	allocs := testing.AllocsPerRun(1000, func() {
		if err := WriteLog(io.Discard, prefix, msg); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Errorf("WriteLog made %v allocations per call; want 0", allocs)
	}
}

func TestWriteLogConcurrently(t *testing.T) {
	const goroutines, lines = 8, 200
	var r recorder
	var wg sync.WaitGroup
	var want []string
	for g := range goroutines {
		// Lines of different lengths, so that a shared buffer shows.
		msg := strings.Repeat(string(rune('a'+g)), 10*(g+1))
		want = append(want, slices.Repeat([]string{fmt.Sprintf("%d: %s\n", g, msg)}, lines)...)
		wg.Go(func() {
			prefix := fmt.Sprint(g)
			for range lines {
				if err := WriteLog(&r, prefix, msg); err != nil {
					t.Errorf("WriteLog: %v", err)
				}
			}
		})
	}
	wg.Wait()
	slices.Sort(r.writes)
	slices.Sort(want)
	if !slices.Equal(r.writes, want) {
		t.Errorf("got %d Write calls with damaged or missing lines; want %d whole lines", len(r.writes), len(want))
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteLogReturnsWriteError(t *testing.T) {
	full := errors.New("disk full")
	if err := WriteLog(failingWriter{full}, "INFO", "lost"); !errors.Is(err, full) {
		t.Errorf("WriteLog = %v; want the writer's error", err)
	}
}

func BenchmarkWriteLog(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if err := WriteLog(io.Discard, "ERROR", "Connection refused"); err != nil {
			b.Fatal(err)
		}
	}
}
