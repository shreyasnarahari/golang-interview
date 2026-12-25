// Package settings holds the configuration of a service. It is read again when the process
// gets a SIGHUP, and requests read it all the time.
package settings

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Settings struct {
	Timeout  time.Duration
	Features map[string]bool
	Limits   map[string]int
}

var Current Settings

// Load reads the file into Current.
func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &Current)
}

// Watch loads the file again after each SIGHUP.
func Watch(path string) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP)
	go func() {
		for range signals {
			if err := Load(path); err != nil {
				log.Fatalf("settings: %v", err)
			}
			log.Printf("settings: %+v", Current)
		}
	}()
}

// Enabled says whether a feature is on for everybody.
func Enabled(feature string) bool { return Current.Features[feature] }

// Limit returns the limit for a customer, or 100.
func Limit(customer string) int {
	if n := Current.Limits[customer]; n != 0 {
		return n
	}
	return 100
}
