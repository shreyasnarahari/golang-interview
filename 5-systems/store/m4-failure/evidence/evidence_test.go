// Package evidence holds the tests that you write in milestone 4. See ../README.md.
package evidence

import (
	"testing"

	"golang-interview/5-systems/store/harness/client"
	"golang-interview/5-systems/store/harness/process"
)

// TestMain is needed for process.Start.
func TestMain(m *testing.M) { process.Main(m) }

// An example of how to start and kill a server. It proves next to nothing: all broken
// versions of M3 pass it.
func TestOneKill(t *testing.T) {
	dir := t.TempDir()
	server := process.Start(t, "-dir", dir)
	c, err := client.Dial(server.Addr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do("SET", "k", "v"); err != nil {
		t.Fatal(err)
	}
	server.Kill()

	server = process.Start(t, "-dir", dir)
	if c, err = client.Dial(server.Addr); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Do("GET", "k"); got != "v" {
		t.Errorf("after a kill, k = %q, %v; want v", got, err)
	}
}
