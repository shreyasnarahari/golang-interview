package registry_test

import (
	"os"
	"slices"
	"testing"
	"time"

	registry "golang-interview/4-engineering/testing/debug"
)

func TestMain(m *testing.M) {
	registry.Default = registry.New(20 * time.Millisecond) // so that the tests are fast
	os.Exit(m.Run())
}

func TestHeartbeatAddsAnInstance(t *testing.T) {
	registry.Default.Heartbeat("db", "10.0.0.9")
	if got := registry.Default.Instances("db"); len(got) != 1 {
		t.Errorf("instances = %q; want 1", got)
	}
}

func TestInstanceExpires(t *testing.T) {
	time.Sleep(20 * time.Millisecond)
	if got := registry.Default.Instances("db"); len(got) != 0 {
		t.Errorf("instances = %q; want none", got)
	}
}

func TestHeartbeatRenews(t *testing.T) {
	for range 4 {
		registry.Default.Heartbeat("db", "10.0.0.1")
		time.Sleep(15 * time.Millisecond)
		if got := registry.Default.Instances("db"); len(got) != 1 {
			t.Errorf("instances = %q; want 1", got)
		}
	}
}

func TestInstancesAreSorted(t *testing.T) {
	t.Parallel()
	want := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"}
	for _, addr := range []string{"10.0.0.3", "10.0.0.1", "10.0.0.2"} {
		registry.Default.Heartbeat("api", addr)
		time.Sleep(time.Millisecond)
	}
	if got := registry.Default.Instances("api"); !slices.Equal(got, want) {
		t.Errorf("instances = %q; want %q", got, want)
	}
}

func TestRemoveTakesOutOneInstance(t *testing.T) {
	t.Parallel()
	registry.Default.Heartbeat("api", "10.0.0.1")
	registry.Default.Heartbeat("api", "10.0.0.2")
	time.Sleep(time.Millisecond)
	registry.Default.Remove("api", "10.0.0.1")
	got := registry.Default.Instances("api")
	if slices.Contains(got, "10.0.0.1") || !slices.Contains(got, "10.0.0.2") {
		t.Errorf("instances = %q; want 10.0.0.2 and not 10.0.0.1", got)
	}
}
