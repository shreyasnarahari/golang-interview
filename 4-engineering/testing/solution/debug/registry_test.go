package registry_test

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	registry "golang-interview/4-engineering/testing/debug"
)

const ttl = time.Minute

func want(t *testing.T, r *registry.Registry, service string, addrs ...string) {
	t.Helper()
	if got := r.Instances(service); !slices.Equal(got, addrs) {
		t.Errorf("instances of %s = %q; want %q", service, got, addrs)
	}
}

func TestHeartbeatAddsAnInstance(t *testing.T) {
	t.Parallel()
	r := registry.New(ttl)
	r.Heartbeat("db", "10.0.0.1")
	want(t, r, "db", "10.0.0.1")
	want(t, r, "api")
}

func TestInstanceExpires(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := registry.New(ttl)
		r.Heartbeat("db", "10.0.0.1")
		time.Sleep(ttl - time.Nanosecond)
		want(t, r, "db", "10.0.0.1")
		time.Sleep(time.Nanosecond)
		want(t, r, "db")
	})
}

func TestHeartbeatRenews(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := registry.New(ttl)
		for range 4 {
			r.Heartbeat("db", "10.0.0.1")
			time.Sleep(ttl - time.Nanosecond)
			want(t, r, "db", "10.0.0.1")
		}
	})
}

func TestInstancesAreSorted(t *testing.T) {
	t.Parallel()
	r := registry.New(ttl)
	for _, addr := range []string{"10.0.0.3", "10.0.0.5", "10.0.0.1", "10.0.0.4", "10.0.0.2"} {
		r.Heartbeat("api", addr)
	}
	want(t, r, "api", "10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5")
}

func TestRemoveTakesOutOneInstance(t *testing.T) {
	t.Parallel()
	r := registry.New(ttl)
	r.Heartbeat("api", "10.0.0.1")
	r.Heartbeat("api", "10.0.0.2")
	r.Remove("api", "10.0.0.1")
	want(t, r, "api", "10.0.0.2")
}
