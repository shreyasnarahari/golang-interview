package repo

import "testing"

func TestMatch(t *testing.T) {
	const lifetimes, debug = "2-concurrency/lifetimes/build", "debug/01-job-queue-stops"
	for _, tt := range []struct {
		name, query string
		want        bool
	}{
		{lifetimes, "lifetimes", true},
		{lifetimes, "lifetimes/build", true},
		{lifetimes, "2/lifetimes", true},
		{lifetimes, "2-concurrency/", true},
		{lifetimes, "lifetime", false},
		{lifetimes, "2/build", false},
		{lifetimes, "lifetimes/build/x", false},
		{debug, "01", true},
		{debug, "debug/01", true},
		{debug, "0", false},
		{debug, "queue", false},
	} {
		if got := Match(tt.name, tt.query); got != tt.want {
			t.Errorf("Match(%q, %q) = %v; want %v", tt.name, tt.query, got, tt.want)
		}
	}
}
