// Package drill is about how the go command chooses versions.
package drill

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
	panic("TODO: implement Select")
}

// Upgrade returns the requirements of the main module after `go get path@version`: the
// requirements in reqs, but at least with this version of path. The main module may need path
// for the first time. It does not lower a version. The result is sorted by path.
func Upgrade(reqs []Module, path, version string) []Module {
	panic("TODO: implement Upgrade")
}
