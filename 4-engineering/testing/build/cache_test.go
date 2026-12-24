package ttlcache_test

import (
	"testing"
	"time"

	ttlcache "golang-interview/4-engineering/testing/build"
)

// Replace this test. It passes, and it would also pass if most of the promises
// in cache.go were broken.
func TestCache(t *testing.T) {
	c := ttlcache.New(10, time.Minute, time.Second, nil)
	defer c.Close()
	c.Set("a", []byte("1"), 1)
	if _, ok := c.Get("a"); !ok {
		t.Error("a is missing")
	}
}
