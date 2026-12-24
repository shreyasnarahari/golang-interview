package ring

import (
	"runtime"
	"testing"
	"time"
	"weak"
)

func Test1And2FillAndEmpty(t *testing.T) {
	for _, capacity := range []int{1, 2, 3, 8} {
		r := New[int](capacity)
		next, want := 0, 0
		for round := range 5 {
			if _, ok := r.Pop(); ok {
				t.Fatalf("capacity %d: Pop on an empty ring = true", capacity)
			}
			for range capacity {
				if !r.Push(next) {
					t.Fatalf("capacity %d, round %d: Push = false before the ring is full", capacity, round)
				}
				next++
			}
			if r.Push(-1) {
				t.Fatalf("capacity %d: Push on a full ring = true", capacity)
			}
			for range capacity {
				if v, ok := r.Pop(); !ok || v != want {
					t.Fatalf("capacity %d, round %d: Pop = %d, %v; want %d, true", capacity, round, v, ok, want)
				}
				want++
			}
		}
	}
}

func Test2PartlyFilled(t *testing.T) {
	r := New[int](3)
	want := 0
	for v := range 100 {
		if !r.Push(v) {
			t.Fatalf("Push(%d) = false with one or two values in a ring of 3", v)
		}
		if v%2 == 1 {
			for range 2 {
				if got, ok := r.Pop(); !ok || got != want {
					t.Fatalf("Pop = %d, %v; want %d, true", got, ok, want)
				}
				want++
			}
		}
	}
}

// Two goroutines, and values that point to memory written by the producer. The race
// detector checks the third promise.
func Test1And3TwoGoroutines(t *testing.T) {
	const n = 20_000
	for _, capacity := range []int{1, 7, 64} {
		r := New[*int](capacity)
		go func() {
			for i := range n {
				v := new(int)
				*v = i
				for !r.Push(v) {
					runtime.Gosched()
				}
			}
		}()
		deadline := time.Now().Add(10 * time.Second)
		for i := range n {
			v, ok := r.Pop()
			for !ok {
				if time.Now().After(deadline) {
					t.Fatalf("capacity %d: value %d never arrived", capacity, i)
				}
				runtime.Gosched()
				v, ok = r.Pop()
			}
			if *v != i {
				t.Fatalf("capacity %d: received %d; want %d", capacity, *v, i)
			}
		}
	}
}

func Test4PoppedValuesAreReleased(t *testing.T) {
	r := New[*[64]byte](4)
	v := new([64]byte)
	w := weak.Make(v)
	r.Push(v)
	if got, _ := r.Pop(); got != v {
		t.Fatal("Pop returned something else")
	}
	// v is not used from here on, so only the ring could keep it alive.
	for range 5 {
		runtime.GC()
		if w.Value() == nil {
			return
		}
	}
	t.Error("the ring still refers to a value that was popped")
	runtime.KeepAlive(r)
}
