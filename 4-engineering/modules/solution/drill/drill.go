// Package drill holds the reference solutions.
package drill

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Module is a module at a certain version. Version is empty for the main module.
type Module struct{ Path, Version string }

// Select returns the versions that a build uses, by Minimal Version Selection: start at the
// main module, follow all requirements, and take the highest version of each path that is
// required anywhere. The result has every path once, without the main module, and is sorted
// by path.
//
// requires returns what a module needs directly. The modules may need each other in a circle.
// Versions have the form vX.Y.Z. Do not call requires twice for the same module, because the
// go command would have to download it again.
func Select(main Module, requires func(Module) []Module) []Module {
	highest := make(map[string]string)
	seen := map[Module]bool{main: true}
	todo := []Module{main}
	for len(todo) > 0 {
		m := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		// Also follow a version that is not the highest. What it needs counts, even if it is
		// not built itself. Without that, the result would depend on the order.
		for _, r := range requires(m) {
			if seen[r] {
				continue
			}
			seen[r] = true
			todo = append(todo, r)
			if v, ok := highest[r.Path]; !ok || compare(r.Version, v) > 0 {
				highest[r.Path] = r.Version
			}
		}
	}
	delete(highest, main.Path) // others may need an older version of the main module
	return sorted(highest)
}

// Upgrade returns the requirements of the main module after `go get path@version`: the
// requirements in reqs, but at least with this version of path. The main module may need path
// for the first time. It does not lower a version. The result is sorted by path.
func Upgrade(reqs []Module, path, version string) []Module {
	versions := map[string]string{path: version}
	for _, r := range reqs {
		if v, ok := versions[r.Path]; !ok || compare(r.Version, v) > 0 {
			versions[r.Path] = r.Version
		}
	}
	return sorted(versions)
}

func sorted(versions map[string]string) []Module {
	var list []Module
	for path, version := range versions {
		list = append(list, Module{path, version})
	}
	slices.SortFunc(list, func(a, b Module) int { return cmp.Compare(a.Path, b.Path) })
	return list
}

// compare compares versions by their numbers: v1.10.0 is higher than v1.9.0.
func compare(a, b string) int {
	return slices.Compare(numbers(a), numbers(b))
}

func numbers(version string) []int {
	var n []int
	for part := range strings.SplitSeq(strings.TrimPrefix(version, "v"), ".") {
		i, _ := strconv.Atoi(part)
		n = append(n, i)
	}
	return n
}
