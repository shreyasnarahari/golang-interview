package versions

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"sync"
	"testing"
)

func put(s *Store, pairs ...string) { // "k=v", and "k" deletes
	changes := make(map[string]*string)
	for _, p := range pairs {
		if p[1:] == "" {
			changes[p] = nil
			continue
		}
		v := p[2:]
		changes[p[:1]] = &v
	}
	s.Put(changes)
}

func want(t *testing.T, sn *Snapshot, key, value string) {
	t.Helper()
	if got, ok := sn.Get(key); got != value || ok != (value != "") {
		t.Errorf("Get(%s) = %q, %t; want %q", key, got, ok, value)
	}
}

func TestSnapshotsDoNotChange(t *testing.T) {
	s := New()
	empty := s.Snapshot()
	put(s, "a=1", "b=1")
	first := s.Snapshot()
	put(s, "a=2", "c=2")
	put(s, "b")
	second := s.Snapshot()
	put(s, "a", "b=3")
	third := s.Snapshot()
	for _, tt := range []struct {
		sn      *Snapshot
		a, b, c string
	}{{empty, "", "", ""}, {first, "1", "1", ""}, {second, "2", "", "2"}, {third, "", "3", "2"}} {
		want(t, tt.sn, "a", tt.a)
		want(t, tt.sn, "b", tt.b)
		want(t, tt.sn, "c", tt.c)
	}
	v := "x"
	changes := map[string]*string{"d": &v}
	s.Put(changes)
	fourth := s.Snapshot()
	v = "changed"
	changes["e"] = &v
	want(t, fourth, "d", "x")
	want(t, fourth, "e", "")
}

func TestOldVersionsAreFreed(t *testing.T) {
	s := New()
	versions := func(when string, want int) {
		t.Helper()
		if n := s.Versions(); n != want {
			t.Errorf("%s: %d versions; want %d", when, n, want)
		}
	}
	for i := range 100 {
		put(s, "a="+strconv.Itoa(i))
	}
	versions("without a snapshot", 1)
	old := s.Snapshot()
	put(s, "a=x", "b=x")
	put(s, "a=y")
	versions("with an old snapshot", 3) // nobody can see a=x
	put(s, "a", "b")
	versions("after a deletion", 2) // a: 99, and that it is deleted. b: nothing, nobody has seen it
	newer := s.Snapshot()
	put(s, "a=z")
	old.Close()
	old.Close()
	want(t, newer, "a", "")
	newer.Close()
	versions("after all have closed", 1)
	put(s, "a")
	versions("empty", 0)
}

func TestOnlyTheMiddleOneCloses(t *testing.T) {
	s := New()
	var open []*Snapshot
	for i := range 3 {
		put(s, "a="+strconv.Itoa(i))
		open = append(open, s.Snapshot())
	}
	put(s, "a=now")
	open[1].Close()
	if n := s.Versions(); n != 3 {
		t.Errorf("%d versions; want 3: the newest, and those that the first and the last snapshot see", n)
	}
	want(t, open[0], "a", "0")
	want(t, open[2], "a", "2")

	x, y := s.Snapshot(), s.Snapshot() // of the same moment
	x.Close()
	x.Close()
	put(s, "a=later")
	want(t, y, "a", "now")
}

func TestAgainstCopies(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	s := New()
	type pair struct {
		sn    *Snapshot
		model map[string]string
	}
	now := make(map[string]string)
	var open []pair
	for range 5000 {
		switch rng.IntN(4) {
		case 0:
			model := make(map[string]string)
			for k, v := range now {
				model[k] = v
			}
			open = append(open, pair{s.Snapshot(), model})
		case 1:
			if len(open) > 0 {
				i := rng.IntN(len(open))
				open[i].sn.Close()
				open = append(open[:i], open[i+1:]...)
			}
		default:
			k := string(rune('a' + rng.IntN(5)))
			if v := strconv.Itoa(rng.IntN(100)); rng.IntN(3) > 0 {
				put(s, k+"="+v)
				now[k] = v
			} else {
				put(s, k)
				delete(now, k)
			}
		}
		if len(open) > 0 {
			p := open[rng.IntN(len(open))]
			for _, k := range []string{"a", "b", "c", "d", "e"} {
				want(t, p.sn, k, p.model[k])
			}
		}
		if t.Failed() {
			return
		}
	}
	for _, p := range open {
		p.sn.Close()
	}
	if n := s.Versions(); n != len(now) {
		t.Errorf("%d versions after everything is closed; want %d", n, len(now))
	}
}

// The sum of two accounts is always 100.
func TestPutIsOneStep(t *testing.T) {
	s := New()
	put(s, "x=50", "y=50")
	var wg sync.WaitGroup
	done := make(chan struct{})
	for g := range 2 {
		wg.Go(func() {
			for i := range 3000 {
				n := (i*7 + g) % 101
				put(s, fmt.Sprint("x=", n), fmt.Sprint("y=", 100-n))
			}
		})
	}
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				sn := s.Snapshot()
				xs, _ := sn.Get("x")
				ys, _ := sn.Get("y")
				again, _ := sn.Get("x")
				sn.Close()
				x, _ := strconv.Atoi(xs)
				y, _ := strconv.Atoi(ys)
				if x+y != 100 || again != xs {
					t.Errorf("x = %s, y = %s, and x = %s", xs, ys, again)
					return
				}
			}
		})
	}
	wg.Wait()
	close(done)
	readers.Wait()
	if n := s.Versions(); n != 2 {
		t.Errorf("%d versions at the end; want 2", n)
	}
}
