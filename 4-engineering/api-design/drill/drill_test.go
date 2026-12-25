package drill

import (
	"maps"
	"slices"
	"sync"
	"testing"
	"time"
)

func collect(t *Tally) (names []string, counts []int) {
	for name, n := range t.All() {
		names, counts = append(names, name), append(counts, n)
	}
	return names, counts
}

func TestTallyZeroValue(t *testing.T) {
	var stats struct { // as in somebody else's program
		requests Tally
	}
	if n := stats.requests.Count("x"); n != 0 {
		t.Errorf("Count of an empty Tally = %d; want 0", n)
	}
	stats.requests.Add("b", 2)
	stats.requests.Add("a", 1)
	stats.requests.Add("b", 3)
	if names, counts := collect(&stats.requests); !slices.Equal(names, []string{"a", "b"}) || !slices.Equal(counts, []int{1, 5}) {
		t.Errorf("All has %v, %v; want a: 1, b: 5", names, counts)
	}
	for range stats.requests.All() {
		break
	}
}

func TestNilTallyIsEmpty(t *testing.T) {
	var none *Tally
	if n := none.Count("x"); n != 0 {
		t.Errorf("Count of nil = %d; want 0", n)
	}
	if names, _ := collect(none); len(names) != 0 {
		t.Errorf("All of nil has %v; want nothing", names)
	}
}

func TestTallyConcurrentUse(t *testing.T) {
	var tally Tally
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				for range 100 {
					tally.Add("n", 1)
					for name := range tally.All() {
						tally.Add(name, 0) // must not block
					}
				}
			})
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Add in a loop over All blocks")
	}
	if n := tally.Count("n"); n != 2000 {
		t.Errorf("Count = %d; want 2000", n)
	}
}

func TestResolve(t *testing.T) {
	r := ClientOptions{}.Resolve()
	if r.Timeout != 30*time.Second || r.Retries != 2 || r.Header["User-Agent"] != DefaultAgent {
		t.Errorf("the zero options mean %+v; want 30s, 2 retries, and the default agent", r)
	}
	r = ClientOptions{Timeout: -1, Retries: new(0), Header: map[string]string{"User-Agent": "me"}}.Resolve()
	if r.Timeout != 0 || r.Retries != 0 || r.Header["User-Agent"] != "me" {
		t.Errorf("no limit, no retries and an agent mean %+v", r)
	}
	r = ClientOptions{Timeout: time.Second, Retries: new(7)}.Resolve()
	if r.Timeout != time.Second || r.Retries != 7 {
		t.Errorf("1s and 7 retries mean %+v", r)
	}
}

func TestResolveKeepsItsHandsOff(t *testing.T) {
	mine := map[string]string{"A": "1"}
	o := ClientOptions{Header: mine}
	r := o.Resolve()
	if !maps.Equal(mine, map[string]string{"A": "1"}) {
		t.Errorf("Resolve has changed the caller's map: %v", mine)
	}
	mine["A"] = "2"
	if r.Header["A"] != "1" {
		t.Error("the result changes when the caller changes the map")
	}
}
