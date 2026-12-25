// Package proxy publishes modules into a directory. The go command can use it as a module
// proxy, with GOPROXY=file:///the/directory, and needs neither a network nor Git.
//
//  1. After Publish, `go get PATH@VERSION` works with this proxy alone.
//  2. A version never changes. Publishing it again returns ErrPublished, and changes nothing,
//     whether or not the files are the same.
//  3. The version has the form vX.Y.Z or vX.Y.Z-PRE, and fits the path of the module: from v2
//     on, the path ends with /vN. Otherwise, Publish returns ErrVersion.
//  4. The archive has the files of the module and nothing else. What belongs to another
//     module (a directory with a go.mod of its own), the directories vendor and .git, and
//     everything that is not a regular file stay out.
//  5. The same files always give the same archive, byte for byte.
//  6. The go command sees a version completely or not at all, also if Publish fails or is
//     interrupted.
//
// The layout of the directory is described at https://go.dev/ref/mod#goproxy-protocol.
package proxy

import "errors"

// ErrPublished says that the version exists already.
var ErrPublished = errors.New("proxy: this version is published already")

// ErrVersion says that the version is not valid for the module.
var ErrVersion = errors.New("proxy: the version is not valid")

// ReleaseDir is the directory with the two modules that you release. The tests use it.
const ReleaseDir = "../release"

// Publish makes the module in dir available as the given version in the directory proxy.
func Publish(dir, version, proxy string) error {
	panic("TODO: implement Publish")
}
