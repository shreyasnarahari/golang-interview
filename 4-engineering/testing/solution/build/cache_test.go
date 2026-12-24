package ttlcache_test

import (
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	ttlcache "golang-interview/4-engineering/testing/build"
)

const (
	ttl   = time.Minute
	sweep = 10 * time.Second
)

// inBubble runs f with a new cache, in virtual time. The bubble also checks that
// Close ends the sweeper: a goroutine that is still blocked at the end fails the
// test.
func inBubble(t *testing.T, capacity int, onEvict func(string), f func(t *testing.T, c *ttlcache.Cache)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		c := ttlcache.New(capacity, ttl, sweep, onEvict)
		defer c.Close()
		f(t, c)
	})
}

func wantValue(t *testing.T, c *ttlcache.Cache, key, want string) {
	t.Helper()
	got, ok := c.Get(key)
	if !ok || string(got) != want {
		t.Errorf("Get(%q) = %q, %v; want %q, true", key, got, ok, want)
	}
}

func wantMissing(t *testing.T, c *ttlcache.Cache, key string) {
	t.Helper()
	if got, ok := c.Get(key); ok {
		t.Errorf("Get(%q) = %q, true; want no entry", key, got)
	}
}

func TestExpiryBoundary(t *testing.T) {
	for _, offset := range []time.Duration{0, 700 * time.Millisecond} {
		inBubble(t, 1, nil, func(t *testing.T, c *ttlcache.Cache) {
			// A cache that rounds the clock is right only at a full second.
			time.Sleep(offset)
			c.Set("a", []byte("1"), 1)
			time.Sleep(ttl - time.Nanosecond)
			wantValue(t, c, "a", "1")
			time.Sleep(time.Nanosecond)
			wantMissing(t, c, "a")
			if n := c.Len(); n != 0 {
				t.Errorf("Len = %d after the entry expired; want 0", n)
			}
		})
	}
}

func TestSetRestartsTheTTL(t *testing.T) {
	inBubble(t, 1, nil, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("a", []byte("1"), 1)
		time.Sleep(ttl - time.Nanosecond)
		c.Set("a", []byte("2"), 1) // the same version may write again
		time.Sleep(ttl - time.Nanosecond)
		wantValue(t, c, "a", "2")
	})
}

func TestOlderVersionsLose(t *testing.T) {
	inBubble(t, 1, nil, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("a", []byte("new"), 5)
		if c.Set("a", []byte("old"), 4) {
			t.Error("Set of an older version returned true")
		}
		wantValue(t, c, "a", "new")
		time.Sleep(ttl)
		if !c.Set("a", []byte("old"), 4) {
			t.Error("an expired entry still blocks older versions")
		}
	})
}

func TestEmptyValuesAreValues(t *testing.T) {
	inBubble(t, 2, nil, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("empty", []byte{}, 0)
		c.Set("nil", nil, 0)
		wantValue(t, c, "empty", "")
		wantValue(t, c, "nil", "")
	})
}

func TestCallersDoNotShareMemory(t *testing.T) {
	inBubble(t, 1, nil, func(t *testing.T, c *ttlcache.Cache) {
		in := []byte("abc")
		c.Set("a", in, 1)
		in[0] = 'X'
		out, _ := c.Get("a")
		out[1] = 'X'
		wantValue(t, c, "a", "abc")
	})
}

func TestEvictsTheLeastRecentlyUsed(t *testing.T) {
	var evicted []string
	onEvict := func(key string) { evicted = append(evicted, key) }
	inBubble(t, 2, onEvict, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("a", nil, 1)
		c.Set("b", nil, 1)
		c.Get("a") // so b is now the oldest
		c.Set("c", nil, 1)
		if want := []string{"b"}; !slices.Equal(evicted, want) {
			t.Errorf("evicted %q; want %q", evicted, want)
		}
		if n := c.Len(); n != 2 {
			t.Errorf("Len = %d; want 2", n)
		}
	})
}

func TestUpdatesAreNotLost(t *testing.T) {
	inBubble(t, 1, nil, func(t *testing.T, c *ttlcache.Cache) {
		const n = 50
		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				c.Update("n", func(old []byte) []byte {
					i, _ := strconv.Atoi(string(old))
					return strconv.AppendInt(nil, int64(i)+1, 10)
				})
			})
		}
		wg.Wait()
		wantValue(t, c, "n", strconv.Itoa(n))
	})
}

// The race detector needs every pair of methods to overlap.
func TestMethodsMayOverlap(t *testing.T) {
	inBubble(t, 3, nil, func(t *testing.T, c *ttlcache.Cache) {
		var wg sync.WaitGroup
		for i := range 4 {
			key := strconv.Itoa(i)
			wg.Go(func() {
				for range 50 {
					c.Set(key, []byte(key), 1)
					c.Get(key)
					c.Update(key, func(old []byte) []byte { return old })
					c.Len()
				}
			})
		}
		wg.Wait()
	})
}

func TestSweeperReportsExpiredEntriesOnce(t *testing.T) {
	var evicted []string
	onEvict := func(key string) { evicted = append(evicted, key) }
	inBubble(t, 2, onEvict, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("a", nil, 1)
		time.Sleep(ttl + 2*sweep)
		synctest.Wait()
		if want := []string{"a"}; !slices.Equal(evicted, want) {
			t.Errorf("evicted %q; want %q", evicted, want)
		}
	})
}

func TestCloseWaitsForOnEvict(t *testing.T) {
	var running atomic.Bool
	onEvict := func(string) {
		running.Store(true)
		time.Sleep(time.Second)
		running.Store(false)
	}
	inBubble(t, 1, onEvict, func(t *testing.T, c *ttlcache.Cache) {
		c.Set("a", nil, 1)
		for !running.Load() {
			time.Sleep(sweep / 100)
			synctest.Wait()
		}
		c.Close()
		if running.Load() {
			t.Error("onEvict was still running when Close returned")
		}
	})
}
