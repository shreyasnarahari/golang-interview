// Package faultfs is a file system in memory that forgets and fails. It is the first part of
// milestone 4 of the store.
//
//  1. After PowerLoss, the content of a file is what it was at its last successful Sync. Of
//     what has happened to it since, any part may be there or not: nothing, all, only the
//     beginning, or the full length with a gap in it.
//  2. The same goes for names. A file that was created, renamed or removed may be missing, or
//     have its old name, or be back, until SyncDir has succeeded. Changes to different names
//     can survive independently, but a Rename happens completely or not at all.
//  3. After a Sync that fails, the data can still be read, but it is not on the disk, and it
//     never will be: no later Sync writes it, not even one that succeeds. The same goes for
//     SyncDir, except that a later SyncDir repairs it.
//  4. After Kill, everything that was written can be read, and is as durable as before.
//  5. After Kill or PowerLoss, files and locks from before are dead.
//  6. The same seed and the same calls have the same result.
//
// All methods may be called at the same time.
package faultfs

import (
	"errors"
	"io"

	"golang-interview/5-systems/store/harness/vfs"
)

// Op is a kind of operation that can fail. Reading cannot.
type Op int

const (
	Any Op = iota // each of the following
	Create
	Write
	Truncate
	Sync
	Rename
	Remove
	SyncDir
)

// ErrPower is the error of everything that is tried after the power has failed.
var ErrPower = errors.New("faultfs: the power is off")

// FS is a file system in memory that fails on demand. MkdirAll is durable at once, because
// no test needs it otherwise.
type FS struct{}

var _ vfs.FS = (*FS)(nil)

// New returns an empty file system. The seed decides what a power loss leaves behind.
func New(seed uint64) *FS {
	panic("TODO: implement New")
}

// Ops returns how many operations there were so far, of any kind of Op.
func (f *FS) Ops() int {
	panic("TODO: implement Ops")
}

// Fail lets the nth operation of that kind from now on fail with err. A Write that fails
// writes a part of its data.
func (f *FS) Fail(op Op, n int, err error) {
	panic("TODO: implement Fail")
}

// CutAt lets the power fail during the nth operation from now on. That one may have its
// effect or not. It and all later ones return ErrPower, until PowerLoss or Kill is called.
func (f *FS) CutAt(n int) {
	panic("TODO: implement CutAt")
}

// Space sets how many bytes can still be written. A Write that needs more writes what fits,
// and returns syscall.ENOSPC. A negative number means no limit.
func (f *FS) Space(n int64) {
	panic("TODO: implement Space")
}

// Kill ends all processes that use the file system. Faults that were ordered and have not
// happened are forgotten.
func (f *FS) Kill() {
	panic("TODO: implement Kill")
}

// PowerLoss ends all processes, and turns the machine off and on again.
func (f *FS) PowerLoss() {
	panic("TODO: implement PowerLoss")
}

// Change changes the content of a file behind everybody's back, on the disk too: a bad
// sector, a bit that has flipped, or a copy that ended early.
func (f *FS) Change(name string, change func([]byte) []byte) error {
	panic("TODO: implement Change")
}

func (f *FS) MkdirAll(dir string) error            { panic("TODO: implement MkdirAll") }
func (f *FS) ReadDir(dir string) ([]string, error) { panic("TODO: implement ReadDir") }
func (f *FS) Create(name string) (vfs.File, error) { panic("TODO: implement Create") }
func (f *FS) Append(name string) (vfs.File, error) { panic("TODO: implement Append") }
func (f *FS) Open(name string) (vfs.File, error)   { panic("TODO: implement Open") }
func (f *FS) Rename(from, to string) error         { panic("TODO: implement Rename") }
func (f *FS) Remove(name string) error             { panic("TODO: implement Remove") }
func (f *FS) SyncDir(dir string) error             { panic("TODO: implement SyncDir") }
func (f *FS) Lock(name string) (io.Closer, error)  { panic("TODO: implement Lock") }
