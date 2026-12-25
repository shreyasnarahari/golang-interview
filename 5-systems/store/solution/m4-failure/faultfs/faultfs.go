// Package faultfs is the reference solution of the first part of milestone 4.
//
// Every file has two contents: what reads see, and what is on the disk for certain. The
// same goes for every directory. Sync makes the second equal to the first. PowerLoss does
// the opposite, except that it is unpredictable what else had reached the disk already.
package faultfs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"sync"
	"syscall"

	"golang-interview/5-systems/store/harness/vfs"
)

// Op is a kind of operation that can fail. Reading cannot.
type Op int

const (
	Any Op = iota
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

// FS is a file system in memory that fails on demand.
type FS struct {
	mu    sync.Mutex
	rng   *rand.Rand
	dirs  map[string]*directory
	locks map[string]bool
	epoch int // increases when all processes end; older files and locks are dead
	ops   int
	space int64 // free bytes; negative means no limit
	cut   int   // the number of the operation at which the power fails, or 0
	off   bool
	fails []*failure
}

type failure struct {
	op  Op
	n   int // how many matching operations are left, with the one that fails
	err error
}

type directory struct {
	names, durable map[string]*inode
	pending        []func(map[string]*inode) // changes since the last SyncDir
}

// inode is a file without a name. The first clean bytes have not changed since the last Sync,
// and data and durable agree on them, unless that Sync has failed. Then durable has zeros
// where the data was dropped, and no later Sync writes it again.
type inode struct {
	data    []byte // what reads see
	durable []byte // what is on the disk
	clean   int
}

// New returns an empty file system. The seed decides what a power loss leaves behind.
func New(seed uint64) *FS {
	return &FS{
		rng:   rand.New(rand.NewPCG(seed, 0)),
		dirs:  make(map[string]*directory),
		locks: make(map[string]bool),
		space: -1,
	}
}

// Ops returns how many operations there were that change something, or sync.
func (f *FS) Ops() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ops
}

// Fail lets the nth operation of that kind from now on fail with err. A Write that fails
// writes a part of its data. After a Sync that fails, the data is still there to be read,
// but it will never reach the disk, even if a later Sync succeeds.
func (f *FS) Fail(op Op, n int, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fails = append(f.fails, &failure{op, n, err})
}

// CutAt lets the power fail during the nth operation from now on. That one and all later
// ones return ErrPower until PowerLoss is called.
func (f *FS) CutAt(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cut = f.ops + n
}

// Space sets how many bytes can still be written. A negative number means no limit.
func (f *FS) Space(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.space = n
}

// Kill ends all processes: open files and locks are dead. What was written is still there.
func (f *FS) Kill() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.epoch++
	clear(f.locks)
	f.fails, f.cut, f.off = nil, 0, false
}

// PowerLoss ends all processes and turns the machine off and on again. What was synced is
// there. Of everything else, any part may be there or not.
func (f *FS) PowerLoss() {
	f.Kill()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, name := range slices.Sorted(maps.Keys(f.dirs)) { // the order decides the random numbers
		d := f.dirs[name]
		kept := f.rng.IntN(4) // 0: no change has reached the disk, 1: all have, 2 and 3: some
		for _, change := range d.pending {
			if kept == 1 || kept > 1 && f.rng.IntN(2) == 0 {
				change(d.durable)
			}
		}
		d.pending = nil
		d.names = maps.Clone(d.durable)
		done := make(map[*inode]bool)
		for _, file := range slices.Sorted(maps.Keys(d.names)) {
			if n := d.names[file]; !done[n] {
				done[n] = true
				n.reboot(f.rng)
			}
		}
	}
}

// write brings the first size bytes of the data to the disk.
func (n *inode) write(size int) {
	n.durable = append(n.durable[:n.clean], n.data[n.clean:size]...)
}

func (n *inode) reboot(rng *rand.Rand) {
	if n.clean < len(n.data) || len(n.durable) != len(n.data) {
		dirty := len(n.data) - n.clean
		switch rng.IntN(4) {
		case 0: // nothing has reached the disk
		case 1: // everything
			n.write(len(n.data))
		case 2: // the beginning
			n.write(n.clean + rng.IntN(dirty+1))
		case 3: // the new length and some of the data
			n.write(len(n.data))
			if dirty > 0 {
				from := n.clean + rng.IntN(dirty)
				clear(n.durable[from : from+rng.IntN(len(n.durable)-from+1)])
			}
		}
	}
	n.data, n.clean = slices.Clone(n.durable), len(n.durable)
}

// begin counts an operation and decides how it ends. If cut is true, the power fails while
// it runs: it may have an effect, and then it returns err.
func (f *FS) begin(op Op) (cut bool, err error) {
	if f.off {
		return false, ErrPower
	}
	f.ops++
	if f.ops == f.cut {
		f.off = true
		return true, ErrPower
	}
	f.fails = slices.DeleteFunc(f.fails, func(x *failure) bool {
		if x.op != Any && x.op != op {
			return false
		}
		if x.n--; x.n == 0 && err == nil {
			err = x.err
		}
		return x.n == 0
	})
	return false, err
}

func (f *FS) dir(name string) (*directory, string, error) {
	d := f.dirs[filepath.Clean(filepath.Dir(name))]
	if d == nil {
		return nil, "", &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return d, filepath.Base(name), nil
}

func (d *directory) change(c func(map[string]*inode)) {
	c(d.names)
	d.pending = append(d.pending, c)
}

// MkdirAll creates a directory. It is durable at once, which a real one is not.
func (f *FS) MkdirAll(dir string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.off {
		return ErrPower
	}
	if dir = filepath.Clean(dir); f.dirs[dir] == nil {
		f.dirs[dir] = &directory{names: make(map[string]*inode), durable: make(map[string]*inode)}
	}
	return nil
}

func (f *FS) ReadDir(dir string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d := f.dirs[filepath.Clean(dir)]
	if d == nil {
		return nil, &fs.PathError{Op: "open", Path: dir, Err: fs.ErrNotExist}
	}
	return slices.Sorted(maps.Keys(d.names)), nil
}

func (f *FS) Create(name string) (vfs.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, base, err := f.dir(name)
	if err != nil {
		return nil, err
	}
	if d.names[base] != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrExist}
	}
	cut, err := f.begin(Create)
	if err != nil && !cut {
		return nil, err
	}
	n := new(inode)
	d.change(func(m map[string]*inode) { m[base] = n })
	return &file{fs: f, node: n, epoch: f.epoch, writable: true}, err
}

func (f *FS) open(name string, writable bool) (vfs.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, base, err := f.dir(name)
	if err != nil {
		return nil, err
	}
	n := d.names[base]
	if n == nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return &file{fs: f, node: n, epoch: f.epoch, writable: writable}, nil
}

func (f *FS) Append(name string) (vfs.File, error) { return f.open(name, true) }
func (f *FS) Open(name string) (vfs.File, error)   { return f.open(name, false) }

func (f *FS) Rename(from, to string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, old, err := f.dir(from)
	if err != nil {
		return err
	}
	if filepath.Clean(filepath.Dir(from)) != filepath.Clean(filepath.Dir(to)) {
		return errors.New("faultfs: Rename works only within a directory")
	}
	n, base := d.names[old], filepath.Base(to)
	if n == nil {
		return &fs.PathError{Op: "rename", Path: from, Err: fs.ErrNotExist}
	}
	cut, err := f.begin(Rename)
	if err == nil || cut {
		d.change(func(m map[string]*inode) {
			delete(m, old)
			m[base] = n
		})
	}
	return err
}

func (f *FS) Remove(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, base, err := f.dir(name)
	if err != nil {
		return err
	}
	if d.names[base] == nil {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrNotExist}
	}
	cut, err := f.begin(Remove)
	if err == nil || cut {
		d.change(func(m map[string]*inode) { delete(m, base) })
	}
	return err
}

func (f *FS) SyncDir(dir string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	d := f.dirs[filepath.Clean(dir)]
	if d == nil {
		return &fs.PathError{Op: "sync", Path: dir, Err: fs.ErrNotExist}
	}
	cut, err := f.begin(SyncDir)
	switch {
	case cut || errors.Is(err, ErrPower):
		return err // PowerLoss decides
	case err != nil:
		d.pending = nil // these changes will never reach the disk
		return err
	}
	d.durable, d.pending = maps.Clone(d.names), nil
	return nil
}

func (f *FS) Lock(name string) (io.Closer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.off {
		return nil, ErrPower
	}
	if name = filepath.Clean(name); f.locks[name] {
		return nil, fmt.Errorf("%w: %s", vfs.ErrLocked, name)
	}
	f.locks[name] = true
	return &lock{f, name, f.epoch}, nil
}

type lock struct {
	fs    *FS
	name  string
	epoch int
}

func (l *lock) Close() error {
	l.fs.mu.Lock()
	defer l.fs.mu.Unlock()
	if l.epoch == l.fs.epoch {
		delete(l.fs.locks, l.name)
	}
	return nil
}

// Change changes a file behind everybody's back, on the disk too: a bad sector, a bit that
// has flipped, or a copy that ended early.
func (f *FS) Change(name string, change func([]byte) []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, base, err := f.dir(name)
	if err != nil {
		return err
	}
	n := d.names[base]
	if n == nil {
		return &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	n.write(len(n.data))
	n.durable = change(n.durable)
	n.data, n.clean = slices.Clone(n.durable), len(n.durable)
	return nil
}

type file struct {
	fs       *FS
	node     *inode
	epoch    int
	offset   int // of the next Read
	writable bool
	closed   bool
}

// use checks that the file can still be used.
func (h *file) use(writing bool) error {
	switch {
	case h.epoch != h.fs.epoch:
		return ErrPower
	case h.closed:
		return fs.ErrClosed
	case writing && !h.writable:
		return syscall.EBADF
	}
	return nil
}

func (h *file) Read(b []byte) (int, error) {
	h.fs.mu.Lock()
	defer h.fs.mu.Unlock()
	if err := h.use(false); err != nil {
		return 0, err
	}
	if h.offset >= len(h.node.data) {
		return 0, io.EOF
	}
	n := copy(b, h.node.data[h.offset:])
	h.offset += n
	return n, nil
}

func (h *file) Write(b []byte) (int, error) {
	h.fs.mu.Lock()
	defer h.fs.mu.Unlock()
	if err := h.use(true); err != nil {
		return 0, err
	}
	cut, err := h.fs.begin(Write)
	n := len(b)
	switch {
	case cut:
	case errors.Is(err, ErrPower):
		return 0, err
	case err != nil:
		n = h.fs.rng.IntN(len(b) + 1)
	}
	if free := h.fs.space; free >= 0 {
		if int64(n) > free {
			n, err = int(free), syscall.ENOSPC
		}
		h.fs.space -= int64(n)
	}
	h.node.data = append(h.node.data, b[:n]...)
	return n, err
}

func (h *file) Truncate(size int64) error {
	h.fs.mu.Lock()
	defer h.fs.mu.Unlock()
	if err := h.use(true); err != nil {
		return err
	}
	n := h.node
	if size < 0 || size > int64(len(n.data)) {
		return syscall.EINVAL
	}
	cut, err := h.fs.begin(Truncate)
	if err != nil && !cut {
		return err
	}
	n.data = n.data[:size]
	n.clean = min(n.clean, int(size))
	return err
}

func (h *file) Sync() error {
	h.fs.mu.Lock()
	defer h.fs.mu.Unlock()
	if err := h.use(true); err != nil {
		return err
	}
	n := h.node
	cut, err := h.fs.begin(Sync)
	switch {
	case cut || errors.Is(err, ErrPower):
		return err // PowerLoss decides
	}
	n.write(len(n.data))
	if err != nil {
		clear(n.durable[n.clean:])
	}
	n.clean = len(n.data)
	return err
}

func (h *file) Close() error {
	h.fs.mu.Lock()
	defer h.fs.mu.Unlock()
	if err := h.use(false); err != nil {
		return err
	}
	h.closed = true
	return nil
}
