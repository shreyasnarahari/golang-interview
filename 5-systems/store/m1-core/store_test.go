package core

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"golang-interview/5-systems/store/harness/history"
)

func forever(v string) Item { return Item{Value: v} }

func collect(s *Store, from, to string) (keys []string, items []Item) {
	for k, it := range s.Range(from, to) {
		keys, items = append(keys, k), append(items, it)
	}
	return keys, items
}

// A random sequence of operations must have the same results as a simple map.
func TestModel(t *testing.T) {
	seed := rand.Uint64()
	t.Logf("seed %d", seed)
	rng := rand.New(rand.NewPCG(seed, 0))
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		model := make(map[string]Item)
		live := func(key string) (Item, bool) {
			it, ok := model[key]
			if ok && !it.Expires.IsZero() && !time.Now().Before(it.Expires) {
				return Item{}, false
			}
			return it, ok
		}
		same := func(a, b Item) bool { return a.Value == b.Value && a.Expires.Equal(b.Expires) }
		for i := range 20_000 {
			key, value := fmt.Sprintf("%02x", rng.IntN(60)), strconv.Itoa(rng.IntN(4))
			want, there := live(key)
			switch op := rng.IntN(100); {
			case op < 30:
				if got, ok := s.Get(key); ok != there || !same(got, want) {
					t.Fatalf("step %d: Get(%s) = %v, %t; want %v, %t", i, key, got, ok, want, there)
				}
			case op < 60:
				it := Item{Value: value}
				if rng.IntN(2) == 0 {
					it.Expires = time.Now().Add(time.Duration(rng.IntN(3000)-100) * time.Millisecond)
				}
				s.Set(key, it)
				model[key] = it
			case op < 75:
				if got := s.Delete(key); got != there {
					t.Fatalf("step %d: Delete(%s) = %t; want %t", i, key, got, there)
				}
				delete(model, key)
			case op < 90:
				old := strconv.Itoa(rng.IntN(4))
				swaps := there && want.Value == old
				if got := s.CompareAndSwap(key, old, value); got != swaps {
					t.Fatalf("step %d: CompareAndSwap(%s, %s, %s) = %t; want %t (the item is %v)", i, key, old, value, got, swaps, want)
				}
				if swaps {
					model[key] = Item{Value: value, Expires: want.Expires}
				}
			case op < 95:
				from, to := fmt.Sprintf("%02x", rng.IntN(60)), fmt.Sprintf("%02x", rng.IntN(60))
				if rng.IntN(4) == 0 {
					to = ""
				}
				var want []string
				for _, k := range slices.Sorted(maps.Keys(model)) {
					if _, ok := live(k); ok && k >= from && (to == "" || k < to) {
						want = append(want, k)
					}
				}
				got, items := collect(s, from, to)
				if !slices.Equal(got, want) {
					t.Fatalf("step %d: Range(%q, %q) has the keys %q; want %q", i, from, to, got, want)
				}
				for j, k := range got {
					if !same(items[j], model[k]) {
						t.Fatalf("step %d: Range(%q, %q) has %v for %s; want %v", i, from, to, items[j], k, model[k])
					}
				}
			case op < 97:
				n := 0
				for k := range model {
					if _, ok := live(k); ok {
						n++
					}
				}
				if got := s.Len(); got != n {
					t.Fatalf("step %d: Len() = %d; want %d", i, got, n)
				}
			default:
				time.Sleep(time.Duration(rng.IntN(500)) * time.Millisecond)
			}
		}
	})
}

// Invariant 1, with the checker in harness/history.
func TestLinearizable(t *testing.T) {
	const clients = 6
	for round := range 150 {
		s := New()
		var rec history.Recorder
		var wg sync.WaitGroup
		for c := range clients {
			rng := rand.New(rand.NewPCG(uint64(round), uint64(c)))
			wg.Go(func() {
				last := "" // the value that this client saw last
				for i := range 30 {
					key := []string{"a", "b"}[rng.IntN(2)]
					value := fmt.Sprintf("%d.%d", c, i)
					switch rng.IntN(6) {
					case 0, 1:
						rec.Do(history.Op{Kind: history.Get, Key: key}, func(op *history.Op) {
							it, ok := s.Get(key)
							op.Value, op.OK = it.Value, ok
							last = it.Value
						})
					case 2:
						rec.Do(history.Op{Kind: history.Set, Key: key, New: value}, func(*history.Op) { s.Set(key, forever(value)) })
					case 3:
						rec.Do(history.Op{Kind: history.Delete, Key: key}, func(op *history.Op) { op.OK = s.Delete(key) })
					default:
						rec.Do(history.Op{Kind: history.CompareAndSwap, Key: key, Old: last, New: value}, func(op *history.Op) {
							op.OK = s.CompareAndSwap(key, op.Old, value)
						})
					}
				}
			})
		}
		wg.Wait()
		s.Close()
		if err := history.Check(rec.Ops()); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
	}
}

// Invariant 1 again, without a recorder that synchronizes the clients.
func TestNoUpdateIsLost(t *testing.T) {
	s := New()
	defer s.Close()
	s.Set("n", forever("0"))
	const clients, each = 8, 500
	var wg sync.WaitGroup
	for range clients {
		wg.Go(func() {
			for range each {
				for {
					it, _ := s.Get("n")
					n, _ := strconv.Atoi(it.Value)
					if s.CompareAndSwap("n", it.Value, strconv.Itoa(n+1)) {
						break
					}
				}
			}
		})
	}
	wg.Wait()
	if it, _ := s.Get("n"); it.Value != strconv.Itoa(clients*each) {
		t.Errorf("%d clients added 1 %d times each, and the result is %s", clients, each, it.Value)
	}
}

func TestExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		has := func(when, key, want string) {
			t.Helper()
			if it, ok := s.Get(key); it.Value != want || ok != (want != "") {
				t.Errorf("%s: Get(%s) = %q, %t; want %q", when, key, it.Value, ok, want)
			}
		}
		end := time.Now().Add(time.Second)
		for _, key := range []string{"plain", "swapped", "kept", "longer", "shorter"} {
			s.Set(key, Item{"old", end})
		}
		s.Set("kept", forever("new"))
		s.Set("longer", Item{"new", end.Add(time.Minute)})
		s.Set("shorter", Item{"new", time.Now().Add(time.Millisecond)})
		s.Set("born dead", Item{"x", time.Now()})
		if !s.CompareAndSwap("swapped", "old", "new") {
			t.Error("CompareAndSwap on a key that will expire = false; want true")
		}
		has("at once", "born dead", "")

		snapshot := s.Range("", "")
		time.Sleep(time.Second - time.Nanosecond)
		has("a moment before", "plain", "old")
		has("a moment before", "swapped", "new")
		has("a moment before", "shorter", "")

		time.Sleep(time.Nanosecond)
		has("at the deadline", "plain", "")
		has("at the deadline", "swapped", "")
		has("at the deadline", "kept", "new")
		has("at the deadline", "longer", "new")
		if s.CompareAndSwap("plain", "old", "new") {
			t.Error("CompareAndSwap swapped an expired value")
		}
		if s.Delete("swapped") {
			t.Error("Delete found an expired key")
		}
		if n := s.Len(); n != 2 {
			t.Errorf("Len() = %d; want 2", n)
		}
		if keys, _ := collect(s, "", ""); !slices.Equal(keys, []string{"kept", "longer"}) {
			t.Errorf("Range has the keys %q; want kept and longer", keys)
		}
		n := 0
		for range snapshot {
			n++
		}
		if n != 5 {
			t.Errorf("a Range from before the deadline has %d keys now; want the 5 that were live then", n)
		}

		time.Sleep(10 * time.Second)
		has("much later", "kept", "new")
		has("much later", "longer", "new")
		time.Sleep(time.Hour)
		has("an hour later", "kept", "new")
		has("an hour later", "longer", "")
	})
}

// A key expires, and at the same moment somebody writes it again.
func TestExpiryKeepsNewerValues(t *testing.T) {
	s := New()
	defer s.Close()
	const keys = 2000
	var wg sync.WaitGroup
	for round := range 5 {
		end := time.Now().Add(20 * time.Millisecond)
		for i := range keys {
			s.Set(strconv.Itoa(i), Item{"old", end.Add(time.Duration(i) * 20 * time.Microsecond)})
		}
		stop := make(chan struct{})
		for range 2 {
			wg.Go(func() {
				for i := 0; ; i++ {
					select {
					case <-stop:
						return
					default:
						s.Get(strconv.Itoa(i % keys)) // may notice that the key has expired
						if i%100 == 0 {
							s.Len()
						}
					}
				}
			})
		}
		time.Sleep(time.Until(end))
		for i := range keys {
			s.Set(strconv.Itoa(i), forever("new"))
			if it, ok := s.Get(strconv.Itoa(i)); !ok || it.Value != "new" {
				t.Fatalf("round %d: Get(%d) = %q, %t right after Set; want new", round, i, it.Value, ok)
			}
		}
		time.Sleep(150 * time.Millisecond)
		close(stop)
		wg.Wait()
		if n := s.Len(); n != keys {
			t.Fatalf("round %d: %d of %d keys are left; expiry removed newer values", round, n, keys)
		}
	}
}

func heapInUse() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc)
}

// Invariant 3: a million writes to a few keys.
func TestMemoryIsProportionalToLiveData(t *testing.T) {
	s := New()
	defer s.Close()
	before := heapInUse()
	later := time.Now().Add(time.Hour)
	for i := range 1_000_000 / 3 { // three writes each
		key := strconv.Itoa(i % 20)
		s.Set(key, Item{key, later.Add(time.Duration(i) * time.Millisecond)})
		s.Set(key, Item{key, later}) // the same deadline over and over
		s.CompareAndSwap(key, key, key)
		if i%1000 == 0 {
			s.Delete(key)
		}
		if i%20_000 == 19_999 {
			if grown := heapInUse() - before; grown > 150<<10 {
				t.Fatalf("20 keys take %d KiB after %d writes", grown>>10, 3*(i+1))
			}
		}
	}
	runtime.KeepAlive(s)
}

func TestExpiredDataIsReleased(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		before := heapInUse()
		end := time.Now().Add(time.Minute)
		big := make([]byte, 1000)
		for i := range 20_000 {
			s.Set(strconv.Itoa(i), Item{string(big), end})
		}
		if grown := heapInUse() - before; grown < 20<<20 {
			t.Fatalf("20,000 values of 1000 bytes take only %d KiB; the test is wrong", grown>>10)
		}
		time.Sleep(time.Minute + time.Second)
		synctest.Wait()
		if grown := heapInUse() - before; grown > 4<<20 {
			t.Errorf("%d KiB are in use one second after all keys have expired", grown>>10)
		}
		runtime.KeepAlive(s)
	})
}

// Invariant 4. The writer always writes a first and b second.
func TestRangeShowsOneMoment(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range 100 {
		s.Set(fmt.Sprintf("m%02d", i), forever("")) // between a and z
	}
	s.Set("a", forever("0"))
	s.Set("z", forever("0"))
	var done atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; !done.Load(); i++ {
			s.Set("a", forever(strconv.Itoa(i)))
			s.Set("z", forever(strconv.Itoa(i)))
		}
	})
	defer wg.Wait()
	defer done.Store(true)
	for range 2000 {
		var a, z int
		for key, it := range s.Range("", "") {
			switch key {
			case "a":
				a, _ = strconv.Atoi(it.Value)
			case "z":
				z, _ = strconv.Atoi(it.Value)
			}
		}
		if z != a && z != a-1 {
			t.Fatalf("Range saw a = %d and z = %d, which was never the case: a is written first", a, z)
		}
	}
}

func TestRangeDoesNotBlockWriters(t *testing.T) {
	s := New() // closed only on success, because Close could block as well
	const n = 1000
	for i := range n {
		s.Set(fmt.Sprintf("%04d", i), forever("old"))
	}
	seq := s.Range("", "")
	done := make(chan struct{})
	go func() {
		defer close(done)
		seen := 0
		for key, it := range seq {
			seen++
			if it.Value != "old" {
				t.Errorf("%s = %q; the loop began before that was written", key, it.Value)
				return
			}
			s.Set(key, forever("new")) // on the way
			s.Set(fmt.Sprintf("%04d", n-seen), forever("new"))
			s.Set(key+"x", forever("new"))
			s.Delete(fmt.Sprintf("%04d", (seen+n/2)%n))
			for range s.Range(key, "") { // a loop in the loop, left early
				break
			}
		}
		if seen != n {
			t.Errorf("the loop saw %d keys; want the %d that were there at its beginning", seen, n)
		}
	}()
	select {
	case <-done:
		s.Close()
	case <-time.After(10 * time.Second):
		t.Fatal("a write in the body of a loop over Range blocks")
	}
}

func TestClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // fails if a goroutine is left behind
		s := New()
		s.Set("k", Item{"v", time.Now().Add(time.Hour)})
		s.Close()
		s.Close()
		New().Close()
	})
}
