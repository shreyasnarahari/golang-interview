package lru

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestOrder(t *testing.T) {
	c := New[string, int](3, 0)
	// want asks for all keys in the order of the alphabet, so that is the order of use then.
	want := func(present ...string) {
		t.Helper()
		for _, k := range []string{"a", "b", "c", "d", "e"} {
			if _, ok := c.Get(k); ok != slices.Contains(present, k) {
				t.Errorf("Get(%s) = %t; want only %v", k, ok, present)
			}
		}
	}
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	if v, ok := c.Get("a"); v != 1 || !ok {
		t.Errorf("Get(a) = %d, %t; want 1", v, ok)
	}
	c.Put("d", 4) // b was not used for the longest time
	want("a", "c", "d")
	c.Put("c", 33) // is a use too
	c.Put("e", 5)
	want("c", "d", "e")
	if v, _ := c.Get("c"); v != 33 {
		t.Errorf("Get(c) = %d; want 33", v)
	}
	if v, ok := c.Get("b"); v != 0 || ok {
		t.Errorf("Get(b) = %d, %t; want nothing", v, ok)
	}
	if c.Len() != 3 {
		t.Errorf("Len = %d; want 3", c.Len())
	}
}

// The same operations on a list that is searched from the beginning each time.
func TestAgainstASimpleModel(t *testing.T) {
	type entry struct{ k, v int }
	rng := rand.New(rand.NewPCG(1, 2))
	for _, size := range []int{1, 2, 7} {
		c := New[int, int](size, 0)
		var model []entry // the last use comes last
		for i := range 5000 {
			k := rng.IntN(2*size + 1)
			at := slices.IndexFunc(model, func(e entry) bool { return e.k == k })
			if rng.IntN(2) == 0 {
				v, ok := c.Get(k)
				if ok != (at >= 0) || ok && v != model[at].v {
					t.Fatalf("size %d, step %d: Get(%d) = %d, %t; the model has %v", size, i, k, v, ok, model)
				}
				if at >= 0 {
					e := model[at]
					model = append(slices.Delete(model, at, at+1), e)
				}
				continue
			}
			c.Put(k, i)
			if at >= 0 {
				model = slices.Delete(model, at, at+1)
			}
			if model = append(model, entry{k, i}); len(model) > size {
				model = model[1:]
			}
			if c.Len() != len(model) {
				t.Fatalf("size %d, step %d: Len = %d; want %d", size, i, c.Len(), len(model))
			}
		}
	}
}

func TestExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New[string, int](10, time.Minute)
		c.Put("a", 1)
		c.Put("b", 1)
		time.Sleep(30 * time.Second)
		c.Put("b", 2)
		if _, ok := c.Get("a"); !ok {
			t.Error("a has expired too early")
		}
		time.Sleep(30 * time.Second)
		if _, ok := c.Get("a"); ok {
			t.Error("a is still there after a minute, because somebody has read it")
		}
		if c.Len() != 1 {
			t.Errorf("Len = %d after an expired entry was found; want 1", c.Len())
		}
		if v, ok := c.Get("b"); v != 2 || !ok {
			t.Errorf("Get(b) = %d, %t; want 2, because its time began again", v, ok)
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	c := New[int, int](50, time.Nanosecond)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 3000 {
				c.Put((g*i)%100, i)
				c.Get(i % 100)
			}
		})
	}
	wg.Wait()
	if c.Len() > 50 {
		t.Errorf("Len = %d; want at most 50", c.Len())
	}
}

// What was thrown away must not be reachable from the cache any more.
func TestEvictedValuesAreFreed(t *testing.T) {
	c := New[int, *[1 << 16]byte](1, 0)
	freed := make(chan struct{})
	func() {
		big := new([1 << 16]byte)
		runtime.AddCleanup(big, func(ch chan struct{}) { close(ch) }, freed)
		c.Put(1, big)
	}()
	c.Put(2, nil)
	for range 50 {
		runtime.GC()
		select {
		case <-freed:
			return
		case <-time.After(time.Millisecond):
		}
	}
	t.Error("a value that was thrown away is still in memory")
	runtime.KeepAlive(c)
}
