// Command show measures how long Get takes, before and during a backup to a slow
// disk.
package main

import (
	"fmt"
	"time"

	configstore "golang-interview/debug/08-reads-stall"
)

type slowDisk struct{}

func (slowDisk) Write(p []byte) (int, error) {
	time.Sleep(time.Millisecond)
	return len(p), nil
}

func main() {
	s := configstore.New()
	for i := range 800 {
		s.SetAll(map[string]string{fmt.Sprint("key-", i): "value"})
	}
	slowest := func(d time.Duration) (longest time.Duration) {
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(time.Millisecond) {
			start := time.Now()
			s.Get("key-1")
			longest = max(longest, time.Since(start))
		}
		return longest
	}
	go func() { // somebody changes the configuration now and then
		for range time.Tick(10 * time.Millisecond) {
			s.SetAll(map[string]string{"key-1": "new"})
		}
	}()
	fmt.Println("slowest Get without a backup:", slowest(300*time.Millisecond).Round(time.Microsecond))
	go func() { _ = s.Backup(slowDisk{}) }()
	fmt.Println("slowest Get during a backup: ", slowest(1200*time.Millisecond).Round(time.Microsecond))
}
