// Package vfs is the part of a file system that the store needs, as an interface. The
// store runs on the real one (OS), and the tests put another in its place, which fails
// when they want it to.
//
// The interface has no convenience on purpose. What the operating system does not promise
// is written next to each method.
package vfs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// FS is a file system. Names are paths with the separator of the system. Errors match
// the errors of package io/fs, such as fs.ErrNotExist.
type FS interface {
	// MkdirAll creates a directory and its parents, if they do not exist.
	MkdirAll(dir string) error
	// ReadDir returns the names of the files in dir, sorted.
	ReadDir(dir string) ([]string, error)
	// Create creates a file for writing. It fails if the name exists. After a power loss
	// the file may be missing, whatever was done to it, until SyncDir has succeeded.
	Create(name string) (File, error)
	// Append opens an existing file. Writes go to its end.
	Append(name string) (File, error)
	// Open opens an existing file for reading.
	Open(name string) (File, error)
	// Rename gives a file another name in the same directory, and replaces the file that
	// has it. Everybody sees the old file or the new one. Which one is there after a power
	// loss is open until SyncDir has succeeded.
	Rename(from, to string) error
	// Remove removes a file. It may come back until SyncDir has succeeded.
	Remove(name string) error
	// SyncDir makes the names in dir durable. It says nothing about what is in the files.
	SyncDir(dir string) error
	// Lock takes the lock with that name, or fails at once if somebody has it. It ends
	// with Close, or with the process.
	Lock(name string) (io.Closer, error)
}

// File is an open file.
type File interface {
	// Read reads from the start of the file to its end.
	io.Reader
	// Write writes at the end of the file. On an error, some of the bytes may have been
	// written. After a power loss, any part of what was not synced may be missing, and
	// not only the end.
	io.Writer
	// Truncate cuts the file off after size bytes.
	Truncate(size int64) error
	// Sync makes the content durable. After an error, nobody knows what is durable, and a
	// second Sync that succeeds does not change that: the system may have dropped the data
	// that it could not write.
	Sync() error
	io.Closer
}

// ErrLocked is returned by Lock when somebody else has the lock.
var ErrLocked = errors.New("vfs: locked by another process")

// OS is the real file system.
type OS struct{}

var _ FS = OS{}

func (OS) MkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }

func (OS) ReadDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func (OS) Create(name string) (File, error) {
	return file(os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0o644))
}

func (OS) Append(name string) (File, error) {
	return file(os.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0))
}

func (OS) Open(name string) (File, error) { return file(os.Open(name)) }

// file keeps a nil *os.File from becoming a File that is not nil.
func file(f *os.File, err error) (File, error) {
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (OS) Rename(from, to string) error { return os.Rename(from, to) }
func (OS) Remove(name string) error     { return os.Remove(name) }

func (OS) SyncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func (OS) Lock(name string) (io.Closer, error) {
	f, err := os.OpenFile(filepath.Clean(name), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	// The kernel gives the lock back when the process ends, in whatever way.
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, name)
		}
		return nil, &os.PathError{Op: "flock", Path: name, Err: err}
	}
	return f, nil
}
