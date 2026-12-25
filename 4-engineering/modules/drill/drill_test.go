package drill

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// parse reads "A1.1", which means version v1.1.0 of the module A. M is the main module.
func parse(s string) Module {
	if s == "M" {
		return Module{Path: "M"}
	}
	return Module{s[:1], "v" + s[1:] + ".0"}
}

func list(s string) (ms []Module) {
	for name := range strings.FieldsSeq(s) {
		ms = append(ms, parse(name))
	}
	return ms
}

func TestSelect(t *testing.T) {
	for name, tt := range map[string]struct {
		graph map[string]string
		want  string
	}{
		"nothing":  {map[string]string{}, ""},
		"diamond":  {map[string]string{"M": "A1.1 B1.2", "A1.1": "C1.3", "B1.2": "C1.4"}, "A1.1 B1.2 C1.4"},
		"numbers":  {map[string]string{"M": "A1.9 B1.0", "B1.0": "A1.10"}, "A1.10 B1.0"},
		"circle":   {map[string]string{"M": "A1.0", "A1.0": "B1.0", "B1.0": "A1.1", "A1.1": "B1.0"}, "A1.1 B1.0"},
		"old main": {map[string]string{"M": "A1.0", "A1.0": "M0.9", "M0.9": "C1.7"}, "A1.0 C1.7"},
		// A1.1 is not built, because B needs A1.2. What A1.1 needs counts nevertheless.
		"needed by nobody": {map[string]string{"M": "A1.1 B1.0", "A1.1": "C1.4", "B1.0": "A1.2", "A1.2": ""}, "A1.2 B1.0 C1.4"},
	} {
		calls := make(map[Module]int)
		got := Select(parse("M"), func(m Module) []Module {
			calls[m]++
			for from, to := range tt.graph {
				if parse(from) == m {
					return list(to)
				}
			}
			return nil
		})
		if !slices.Equal(got, list(tt.want)) {
			t.Errorf("%s: Select = %v; want %v", name, got, list(tt.want))
		}
		for m, n := range calls {
			if n > 1 {
				t.Errorf("%s: requires was called %d times for %v", name, n, m)
			}
		}
	}
}

// The result must not depend on the order of the requirements, and each module in it must be
// at least as new as everybody wants it.
func TestSelectRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		graph := make(map[Module][]Module)
		random := func() Module {
			return Module{string(rune('A' + rng.IntN(6))), fmt.Sprintf("v1.%d.0", rng.IntN(12))}
		}
		for range 40 {
			from := random()
			graph[from] = append(graph[from], random())
		}
		main := Module{Path: "M"}
		graph[main] = []Module{random(), random()}
		first := Select(main, func(m Module) []Module { return graph[m] })
		for m := range maps.Keys(graph) {
			rng.Shuffle(len(graph[m]), func(i, j int) { graph[m][i], graph[m][j] = graph[m][j], graph[m][i] })
		}
		if again := Select(main, func(m Module) []Module { return graph[m] }); !slices.Equal(first, again) {
			t.Fatalf("the order of the requirements changes the result: %v, %v", first, again)
		}
		chosen := make(map[string]string)
		for _, m := range first {
			chosen[m.Path] = m.Version
		}
		for _, m := range append(first, main) {
			for _, r := range graph[m] {
				var have, want int
				_, err1 := fmt.Sscanf(chosen[r.Path], "v1.%d.0", &have)
				_, err2 := fmt.Sscanf(r.Version, "v1.%d.0", &want)
				if err1 != nil || err2 != nil || have < want {
					t.Fatalf("%v needs %v, and the result has %q", m, r, chosen[r.Path])
				}
			}
		}
	}
}

func TestUpgrade(t *testing.T) {
	for _, tt := range []struct{ reqs, path, version, want string }{
		{"A1.1 B1.0", "A", "v1.2.0", "A1.2 B1.0"},
		{"B1.0", "A", "v1.2.0", "A1.2 B1.0"},
		{"A1.10 B1.0", "A", "v1.9.0", "A1.10 B1.0"},
		{"", "A", "v1.9.0", "A1.9"},
	} {
		reqs := list(tt.reqs)
		before := slices.Clone(reqs)
		if got := Upgrade(reqs, tt.path, tt.version); !slices.Equal(got, list(tt.want)) {
			t.Errorf("Upgrade(%s, %s@%s) = %v; want %v", tt.reqs, tt.path, tt.version, got, list(tt.want))
		}
		if !slices.Equal(reqs, before) {
			t.Error("Upgrade has changed its argument")
		}
	}
}
