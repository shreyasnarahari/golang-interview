package callback

import (
	"bytes"
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestSum(t *testing.T) {
	big := bytes.Repeat([]byte{1}, 100_000)
	for _, tt := range []struct {
		parts [][]byte
		want  uint64
	}{
		{nil, 0},
		{[][]byte{{1, 2, 3}}, 6},
		{[][]byte{{1, 2, 3}, nil, {}, {255}}, 261},
		{[][]byte{big, big[1:], big[:7]}, 200_006},
	} {
		if got := Sum(tt.parts); got != tt.want {
			t.Errorf("Sum of %d parts = %d; want %d", len(tt.parts), got, tt.want)
		}
	}
}

func TestVisit(t *testing.T) {
	var got []int
	Visit(5, func(i int) bool {
		got = append(got, i)
		runtime.GC()
		return i < 3
	})
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("Visit has called f with %v; want 0 to 3, and then it returned false", got)
	}
	Visit(0, func(int) bool { t.Error("f was called for n = 0"); return false })

	pairs := 0
	Visit(10, func(int) bool {
		Visit(10, func(int) bool { pairs++; return true })
		return true
	})
	if pairs != 100 {
		t.Errorf("a Visit in a Visit has %d calls; want 100", pairs)
	}
}

func TestVisitConcurrently(t *testing.T) {
	var wg sync.WaitGroup
	for c := range 20 {
		wg.Go(func() {
			sum := 0
			Visit(100, func(i int) bool { sum += c; return true })
			if sum != 100*c {
				t.Errorf("client %d got %d; want %d: somebody else's function was called", c, sum, 100*c)
			}
		})
	}
	wg.Wait()
}

func TestPanicInACallback(t *testing.T) {
	defer func() {
		if r := recover(); r != "stop" {
			t.Errorf("Visit panicked with %v; want stop", r)
		}
		n := 0
		Visit(3, func(int) bool { n++; return true })
		if n != 3 {
			t.Errorf("after a panic, Visit makes %d calls; want 3", n)
		}
	}()
	Visit(3, func(int) bool { panic("stop") })
}

// Whatever Visit gives to C has to be given back, or the closures stay in memory for ever.
func TestVisitKeepsNothing(t *testing.T) {
	freed := make(chan struct{})
	func() {
		big := new([1 << 20]byte)
		runtime.AddCleanup(big, func(c chan struct{}) { close(c) }, freed)
		Visit(1, func(i int) bool { big[i]++; return true })
	}()
	for range 50 {
		runtime.GC()
		select {
		case <-freed:
			return
		default:
			runtime.Gosched()
		}
	}
	t.Error("what the closure uses is still in memory after Visit")
}
