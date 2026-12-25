package broadcast

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func drain[T any](ch <-chan T) (all []T) {
	for m := range ch {
		all = append(all, m)
	}
	return all
}

func upTo(n int) (all []int) {
	for i := range n {
		all = append(all, i)
	}
	return all
}

func TestSlowReaderIsThrownOut(t *testing.T) {
	r := New[int]()
	fast, _ := r.Subscribe(100)
	slow, cancel := r.Subscribe(3)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 50 {
			r.Publish(i) // nobody reads yet
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Publish waits for a subscriber")
	}
	if n := r.Len(); n != 1 {
		t.Errorf("Len = %d; want 1, because the slow one is out", n)
	}
	if got := drain(slow); !slices.Equal(got, upTo(3)) {
		t.Errorf("the slow subscriber got %v; want 0 to 2, and then the end", got)
	}
	cancel() // too late, and allowed
	r.Close()
	if got := drain(fast); !slices.Equal(got, upTo(50)) {
		t.Errorf("the fast subscriber got %v; want 0 to 49", got)
	}
}

func TestCancelAndClose(t *testing.T) {
	r := New[string]()
	a, cancelA := r.Subscribe(5)
	r.Publish("one")
	b, cancelB := r.Subscribe(5)
	r.Publish("two")
	cancelA()
	cancelA()
	r.Publish("three")
	if got := drain(a); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("a got %v; want one, two", got)
	}
	r.Close()
	r.Close()
	cancelB()
	r.Publish("four")
	if got := drain(b); !slices.Equal(got, []string{"two", "three"}) {
		t.Errorf("b got %v; want two, three", got)
	}
	c, cancelC := r.Subscribe(5)
	if got := drain(c); len(got) != 0 || r.Len() != 0 {
		t.Errorf("after Close, a subscriber got %v, and Len = %d", got, r.Len())
	}
	cancelC()
}

// Everybody comes, goes and talks at the same time. The messages have a number for each
// speaker, so a gap can be seen.
func TestConcurrentUse(t *testing.T) {
	type message struct{ speaker, n int }
	r := New[message]()
	const speakers, each = 4, 500
	var listeners, talking sync.WaitGroup
	for range 10 {
		ch, cancel := r.Subscribe(speakers * each)
		listeners.Go(func() {
			defer cancel()
			next := make([]int, speakers)
			for m := range ch {
				if m.n != next[m.speaker] {
					t.Errorf("message %d of speaker %d came after %d", m.n, m.speaker, next[m.speaker]-1)
					return
				}
				next[m.speaker]++
			}
			for s, n := range next {
				if n != each {
					t.Errorf("speaker %d: %d messages; want %d", s, n, each)
				}
			}
		})
	}
	stop := make(chan struct{})
	for range 4 { // some who do not stay, and some who do not read
		listeners.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					_, cancel := r.Subscribe(1)
					cancel()
				}
			}
		})
	}
	for s := range speakers {
		talking.Go(func() {
			for n := range each {
				r.Publish(message{s, n})
			}
		})
	}
	talking.Wait()
	close(stop)
	r.Close()
	listeners.Wait()
}
