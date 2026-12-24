package drill

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func filled(vals ...int) chan int {
	c := make(chan int, len(vals)+1)
	for _, v := range vals {
		c <- v
	}
	return c
}

func closed(vals ...int) chan int {
	c := filled(vals...)
	close(c)
	return c
}

func TestMergeForwardsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		go func() {
			defer close(a)
			a <- 1
		}()
		go func() {
			defer close(b)
			for i := range 5 {
				time.Sleep(time.Second)
				b <- 10 + i
			}
		}()
		var got []int
		for v := range Merge(a, b) {
			got = append(got, v)
		}
		if want := []int{1, 10, 11, 12, 13, 14}; !slices.Equal(got, want) {
			t.Errorf("received %v; want %v", got, want)
		}
	})
}

// In a bubble, time moves only if every goroutine is blocked. A Merge that spins
// on the closed channel stops the clock, and the test times out.
func TestMergeSleepsWhileOneChannelIsClosed(t *testing.T) {
	done := make(chan bool)
	go func() {
		defer close(done)
		synctest.Test(t, func(t *testing.T) {
			b := make(chan int)
			out := Merge(closed(), b)
			time.Sleep(time.Second)
			close(b)
			if _, ok := <-out; ok {
				t.Error("received a value; want none")
			}
		})
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Merge keeps running while there is nothing to forward")
	}
}

func TestUntilEndsWithTheChannel(t *testing.T) {
	if got := slices.Collect(Until(t.Context(), closed(1, 2, 3))); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("received %v; want [1 2 3]", got)
	}
	for v := range Until(t.Context(), closed(1, 2, 3)) {
		if v == 2 {
			break // must not panic
		}
	}
}

func TestUntilEndsWithTheContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		for v := range Until(ctx, make(chan int)) {
			t.Errorf("received %d from an empty channel", v)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("the loop ended after %v; want 1s", d)
		}
	})
}

func TestUntilTakesNothingAfterTheEnd(t *testing.T) {
	for range 50 { // select would get it right in half of the rounds by luck
		ctx, cancel := context.WithCancel(t.Context())
		in := filled(1, 2, 3, 4)
		n := 0
		for range Until(ctx, in) {
			n++
			cancel()
		}
		cancel()
		if n != 1 || len(in) != 3 {
			t.Fatalf("received %d values and left %d; want 1 and 3", n, len(in))
		}
	}
}

func TestNextPrefersHigh(t *testing.T) {
	high, low := make(chan int, 100), make(chan int, 100)
	for range 100 {
		high <- 1
		low <- 2
	}
	for i := range 100 {
		if v, ok := Next(high, low); v != 1 || !ok {
			t.Fatalf("receive %d returned %d, %v; want 1, true: high is not empty", i, v, ok)
		}
	}
	if v, ok := Next(high, low); v != 2 || !ok {
		t.Errorf("Next = %d, %v; want 2, true: high is empty", v, ok)
	}
}

func TestNextWaits(t *testing.T) {
	for name, pick := range map[string]func(high, low chan int) chan int{
		"high": func(high, _ chan int) chan int { return high },
		"low":  func(_, low chan int) chan int { return low },
	} {
		synctest.Test(t, func(t *testing.T) {
			high, low := make(chan int), make(chan int)
			time.AfterFunc(time.Second, func() { pick(high, low) <- 7 })
			if v, ok := Next(high, low); v != 7 || !ok {
				t.Errorf("%s: Next = %d, %v; want 7, true", name, v, ok)
			}
		})
	}
}

func TestNextWithClosedChannels(t *testing.T) {
	for range 20 {
		if v, ok := Next(closed(), filled(2)); v != 2 || !ok {
			t.Fatalf("high closed: Next = %d, %v; want 2, true", v, ok)
		}
		if v, ok := Next(filled(1), closed()); v != 1 || !ok {
			t.Fatalf("low closed: Next = %d, %v; want 1, true", v, ok)
		}
		if v, ok := Next(closed(), closed()); ok {
			t.Fatalf("both closed: Next = %d, true; want false", v)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		high, low := make(chan int), closed()
		time.AfterFunc(time.Second, func() { high <- 1 })
		if v, ok := Next(high, low); v != 1 || !ok {
			t.Errorf("low closed, high later: Next = %d, %v; want 1, true", v, ok)
		}
	})
}
