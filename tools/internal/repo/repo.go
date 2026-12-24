// Package repo holds what the tools share: where the module is, and how a unit
// is named on the command line.
package repo

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Root returns the nearest parent directory with a go.mod.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside a Go module")
		}
		dir = parent
	}
}

// Match reports whether query names the unit with the given slash-separated
// name. The query is one or more consecutive elements of the name. An element
// may be cut short at a dash, so "debug/01" names "debug/01-job-queue-stops".
func Match(name, query string) bool {
	have := strings.Split(name, "/")
	want := strings.Split(strings.Trim(query, "/"), "/")
	for start := 0; start+len(want) <= len(have); start++ {
		ok := true
		for i, w := range want {
			h := have[start+i]
			if h != w && !strings.HasPrefix(h, w+"-") {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
