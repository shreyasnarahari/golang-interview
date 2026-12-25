package metrics

import (
	"maps"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestCounters(t *testing.T) {
	r := New()
	r.Counter("requests", "method", "GET", "status", "200").Add(2)
	r.Counter("requests", "status", "200", "method", "GET").Add(3) // the same one
	r.Counter("requests", "method", "POST", "status", "200").Add(1)
	r.Counter("requests").Add(7)
	r.Counter("unused", "a", "b")
	r.Counter("odd", "text", "a\\b\"c\nd").Add(1)
	r.Counter("tricky", "a", `1",b="2`).Add(1) // looks like two labels
	r.Counter("tricky", "a", "1", "b", "2").Add(10)
	want := map[string]int64{
		`requests{method="GET",status="200"}`: 5, `requests{method="POST",status="200"}`: 1, `requests`: 7,
		`odd{text="a\\b\"c\nd"}`: 1, `tricky{a="1\",b=\"2"}`: 1, `tricky{a="1",b="2"}`: 10,
	}
	if got := r.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("Snapshot = %v\nwant %v", got, want)
	}
	if a, b := r.Counter("x", "k", "v"), r.Counter("x", "k", "v"); a != b {
		t.Error("the same name and labels give two counters")
	}
	labels := []string{"z", "1", "a", "2"}
	r.Counter("y", labels...)
	if labels[0] != "z" {
		t.Error("Counter has changed the arguments of its caller")
	}
}

func TestMistakesPanic(t *testing.T) {
	r := New()
	for name, f := range map[string]func(){
		"a label without a value": func() { r.Counter("x", "a") },
		"a label that is twice":   func() { r.Counter("x", "a", "1", "a", "2") },
		"a negative number":       func() { r.Counter("x").Add(-1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

func TestTooManySeries(t *testing.T) {
	r := New()
	for i := range 5000 {
		r.Counter("requests", "user", strconv.Itoa(i)).Add(1)
	}
	r.Counter("requests", "user", "7").Add(1) // known already
	r.Counter("others", "user", "7").Add(1)
	got := r.Snapshot()
	if len(got) != MaxSeries+2 {
		t.Errorf("there are %d counters; want %d, one for the overflow, and one of another name", len(got), MaxSeries)
	}
	if n := got[`requests{overflow="true"}`]; n != 4000 {
		t.Errorf("the overflow has %d; want 4000", n)
	}
	if got[`requests{user="7"}`] != 2 || got[`others{user="7"}`] != 1 {
		t.Errorf("known counters have %d and %d; want 2 and 1", got[`requests{user="7"}`], got[`others{user="7"}`])
	}
}

func TestConcurrentUse(t *testing.T) {
	r := New()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 20_000 {
				r.Counter("n", "k", strconv.Itoa(i%10)).Add(1)
				if i%5000 == 0 {
					r.Snapshot()
				}
			}
		})
	}
	wg.Wait()
	var sum int64
	for _, n := range r.Snapshot() {
		sum += n
	}
	if sum != 160_000 {
		t.Errorf("the sum is %d; want 160000", sum)
	}
}

// Several goroutines ask for a new counter at the same moment. All have to get the same one.
func TestNewCounterAtTheSameMoment(t *testing.T) {
	r := New()
	for round := range 1000 {
		name := strconv.Itoa(round)
		begin := make(chan struct{})
		var wg sync.WaitGroup
		for range 6 {
			wg.Go(func() {
				<-begin
				r.Counter(name, "a", "b").Add(1)
			})
		}
		close(begin)
		wg.Wait()
		if n := r.Snapshot()[name+`{a="b"}`]; n != 6 {
			t.Fatalf("round %d: six goroutines counted, and the counter is %d", round, n)
		}
	}
}

// Add is on the path of every request.
func TestAddIsCheap(t *testing.T) {
	r := New()
	c := r.Counter("n")
	if n := testing.AllocsPerRun(1000, func() { c.Add(1) }); n > 0 {
		t.Errorf("Add allocates %v times", n)
	}
	// It does not wait for the registry either, whatever that is doing.
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 20_000 {
		r.Counter(strconv.Itoa(i)).Add(1)
	}
	for range 2 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					r.Snapshot() // takes some ms
				}
			}
		})
	}
	begin := time.Now()
	for range 100_000 {
		c.Add(1)
	}
	if took := time.Since(begin); took > 500*time.Millisecond {
		t.Errorf("100,000 calls of Add took %v while others read all counters", took)
	}
	close(stop)
	wg.Wait()
}
