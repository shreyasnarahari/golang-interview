// Package durable is the reference solution of milestone 3.
//
// The state is in memory, in a core.Store. Every change is a record in a log, which is
// synced before the change becomes visible. A snapshot replaces the logs before it:
//
//	wal-N    the frames from number N on
//	snap-N   the state before frame N
//
// So the state is the latest snapshot and the logs from its number on.
package durable

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"iter"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
)

// ErrCorrupt says that the files are damaged. Errors from Open wrap it.
var ErrCorrupt = errors.New("durable: the data is damaged")

// errClosed is the error of a write after Close.
var errClosed = errors.New("durable: the store is closed")

// Options are the options of Open. The zero value is the safe choice.
type Options struct {
	// FS is the file system. nil means the real one.
	FS vfs.FS
	// SyncEvery is how long a write that has returned may stay without protection from a
	// power loss. 0 means not at all: every write is durable when it returns.
	SyncEvery time.Duration
}

// Store is a core.Store that survives its process. All methods may be called at the same
// time.
type Store struct {
	fs   vfs.FS
	dir  string
	opts Options
	lock io.Closer
	mem  *core.Store // has only what is in the log

	snapshots sync.Mutex // held during a Snapshot; taken before mu

	mu     sync.Mutex // makes the order in the log and in mem the same
	log    *log
	failed error // why writes are refused, or nil

	quit chan struct{}
	done sync.WaitGroup
}

// Open opens the store in dir, or creates it. If another Store has the directory open, it
// returns vfs.ErrLocked.
func Open(dir string, opts Options) (_ *Store, err error) {
	if opts.FS == nil {
		opts.FS = vfs.OS{}
	}
	if err := opts.FS.MkdirAll(dir); err != nil {
		return nil, err
	}
	lock, err := opts.FS.Lock(filepath.Join(dir, "LOCK"))
	if err != nil {
		return nil, err
	}
	s := &Store{fs: opts.FS, dir: dir, opts: opts, lock: lock, mem: core.New(), quit: make(chan struct{})}
	if err := s.recover(); err != nil {
		s.mem.Close()
		return nil, errors.Join(err, lock.Close())
	}
	if opts.SyncEvery > 0 {
		s.done.Go(s.syncLoop)
	}
	return s, nil
}

func (s *Store) path(prefix string, n uint64) string {
	return filepath.Join(s.dir, fmt.Sprintf("%s-%016x", prefix, n))
}

// numbers returns the numbers of the files with that prefix, in ascending order.
func numbers(names []string, prefix string) []uint64 {
	var found []uint64
	for _, name := range names {
		if digits, ok := strings.CutPrefix(name, prefix+"-"); ok {
			if n, err := strconv.ParseUint(digits, 16, 64); err == nil {
				found = append(found, n)
			}
		}
	}
	slices.Sort(found)
	return found
}

// recover reads the files into mem and opens a log for the next frames.
func (s *Store) recover() error {
	names, err := s.fs.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, name := range names { // work that was never finished
		if strings.HasSuffix(name, ".tmp") {
			if err := s.fs.Remove(filepath.Join(s.dir, name)); err != nil {
				return err
			}
		}
	}
	snaps, logs := numbers(names, "snap"), numbers(names, "wal")
	next := uint64(1)
	switch {
	case len(snaps) > 0:
		next = snaps[len(snaps)-1]
		if err := s.load(next); err != nil {
			return err
		}
		// We see the snapshot, but its name may not be durable yet. What it replaces may go
		// only afterwards.
		if err := s.fs.SyncDir(s.dir); err != nil {
			return err
		}
		if err := s.removeBefore(next); err != nil {
			return err
		}
		logs = slices.DeleteFunc(logs, func(n uint64) bool { return n < next })
	case len(logs) == 0: // a new store
		file, err := s.fs.Create(s.path("wal", next))
		if err != nil {
			return err
		}
		s.log, err = s.begin(file, next)
		return err
	}
	if len(logs) == 0 {
		return fmt.Errorf("%w: %s is missing", ErrCorrupt, s.path("wal", next))
	}
	var size int64
	for i, n := range logs {
		if n != next {
			return fmt.Errorf("%w: %s is missing", ErrCorrupt, s.path("wal", next))
		}
		last := i == len(logs)-1
		if next, size, err = replay(s.fs, s.path("wal", n), n, last, func(r record) { r.apply(s.mem) }); err != nil {
			return err
		}
	}
	s.log, err = s.renew(logs[len(logs)-1], next, size)
	return err
}

// renew writes the last log again, without an unfinished frame at its end, and opens it.
//
// Opening the old one for appending would not be enough. What we have just read may be
// only in memory, because the process before us ended between a write and its sync. A sync
// would help against that, but not after one that has failed: then the system believes
// that the data is on disk, and shows it to us, and it is not there.
func (s *Store) renew(first, next uint64, size int64) (*log, error) {
	name := s.path("wal", first)
	old, err := s.fs.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = old.Close() }()
	if err := s.replace(name, func(w io.Writer) error {
		_, err := io.CopyN(w, old, size)
		return err
	}); err != nil {
		return nil, err
	}
	file, err := s.fs.Append(name)
	if err != nil {
		return nil, err
	}
	return &log{file: file, size: size, first: first, next: next, durable: next - 1}, nil
}

// replace writes a file so that the name leads to the old content or to all of the new, and
// to the new one for certain when it returns.
func (s *Store) replace(name string, write func(io.Writer) error) (err error) {
	tmp := name + ".tmp"
	file, err := s.fs.Create(tmp)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = s.fs.Remove(tmp)
		}
	}()
	w := bufio.NewWriterSize(file, 1<<16)
	if err := write(w); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := errors.Join(w.Flush(), file.Sync(), file.Close()); err != nil {
		return err
	}
	if err := s.fs.Rename(tmp, name); err != nil {
		return err
	}
	return s.fs.SyncDir(s.dir)
}

// begin makes a new file the log whose first frame is n. A synced file is worth nothing as
// long as its name can be lost.
func (s *Store) begin(file vfs.File, n uint64) (*log, error) {
	if err := s.fs.SyncDir(s.dir); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &log{file: file, first: n, next: n, durable: n - 1}, nil
}

// removeBefore removes the files that snapshot n replaces.
func (s *Store) removeBefore(n uint64) error {
	names, err := s.fs.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, prefix := range []string{"wal", "snap"} {
		for _, old := range numbers(names, prefix) {
			if old < n {
				if err := s.fs.Remove(s.path(prefix, old)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// load reads snapshot n into mem. It was synced before it got its name, so all of it has to
// be valid.
func (s *Store) load(n uint64) error {
	complete := false
	name := s.path("snap", n)
	_, _, err := replay(s.fs, name, 1, false, func(r record) {
		complete = r.op == opEnd
		r.apply(s.mem)
	})
	if err == nil && !complete {
		err = fmt.Errorf("%w: %s has no end", ErrCorrupt, name)
	}
	return err
}

// Get works like the method of core.Store.
func (s *Store) Get(key string) (core.Item, bool) { return s.mem.Get(key) }

// Range works like the method of core.Store.
func (s *Store) Range(from, to string) iter.Seq2[string, core.Item] { return s.mem.Range(from, to) }

// Len works like the method of core.Store.
func (s *Store) Len() int { return s.mem.Len() }

// Set works like the method of core.Store.
func (s *Store) Set(key string, it core.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commitLocked(setRecord(key, it))
}

// Delete works like the method of core.Store.
func (s *Store) Delete(key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.mem.Get(key); !ok {
		return false, s.failed
	}
	err := s.commitLocked(record{op: opDelete, key: key})
	return err == nil, err
}

// CompareAndSwap works like the method of core.Store.
func (s *Store) CompareAndSwap(key, old, new string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.mem.Get(key)
	if !ok || it.Value != old {
		return false, s.failed
	}
	it.Value = new
	err := s.commitLocked(setRecord(key, it))
	return err == nil, err
}

// commitLocked writes a change to the log and then to mem.
func (s *Store) commitLocked(r record) error {
	if s.failed != nil {
		return s.failed
	}
	broken, err := s.log.append(r.encode())
	if broken {
		s.failLocked(err)
	}
	if err != nil {
		return err
	}
	if s.opts.SyncEvery == 0 {
		if err := s.syncLocked(); err != nil {
			return err
		}
	}
	// From here on, others can see it. So it had to be durable before.
	r.apply(s.mem)
	return nil
}

// syncLocked makes the log durable. It is not tried again after an error: the system may
// have dropped what it could not write, and would then report a success for nothing.
func (s *Store) syncLocked() error {
	if s.failed != nil {
		return s.failed
	}
	if err := s.log.sync(); err != nil {
		s.failLocked(err)
		return s.failed
	}
	return nil
}

func (s *Store) failLocked(err error) {
	s.failed = fmt.Errorf("durable: no writes are possible until the store is opened again: %w", err)
}

// syncLoop syncs twice per interval, so that no write is older than that.
func (s *Store) syncLoop() {
	ticker := time.NewTicker(max(s.opts.SyncEvery/2, 1))
	defer ticker.Stop()
	for {
		select {
		case <-s.quit:
			return
		case <-ticker.C:
			s.mu.Lock()
			if s.log.durable != s.log.next-1 {
				_ = s.syncLocked() // the next write reports it
			}
			s.mu.Unlock()
		}
	}
}

// Snapshot writes the current state to disk and removes what it replaces. If it returns an
// error, nothing is lost, and it can be called again.
func (s *Store) Snapshot() error {
	s.snapshots.Lock()
	defer s.snapshots.Unlock()
	n, items, err := s.rotate()
	if err != nil {
		return err
	}
	if err := s.replace(s.path("snap", n), func(w io.Writer) error {
		seq := uint64(0)
		var buf []byte
		write := func(r record) error {
			seq++
			buf = appendFrame(buf[:0], frame{seq: seq, payload: r.encode()})
			_, err := w.Write(buf)
			return err
		}
		for key, it := range items {
			if err := write(setRecord(key, it)); err != nil {
				return err
			}
		}
		return write(record{op: opEnd})
	}); err != nil {
		return err
	}
	return s.removeBefore(n)
}

// rotate starts a new log, and returns its first number and the state at that moment.
func (s *Store) rotate() (uint64, iter.Seq2[string, core.Item], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// A log that is not the last one has to be complete.
	if err := s.syncLocked(); err != nil {
		return 0, nil, err
	}
	n := s.log.next
	if s.log.first == n {
		return n, s.mem.Range("", ""), nil // nothing was written since the last time
	}
	file, err := s.fs.Create(s.path("wal", n))
	if err != nil {
		return 0, nil, err // nothing has changed
	}
	next, err := s.begin(file, n)
	if err != nil {
		// Nobody knows whether the new log will be there after a restart. So neither of the
		// two can take the next frame.
		s.failLocked(err)
		return 0, nil, err
	}
	_ = s.log.file.Close()
	s.log = next
	return n, s.mem.Range("", ""), nil
}

// Close makes every write durable and closes the store. Afterwards, writes return an error.
func (s *Store) Close() error {
	s.mu.Lock()
	if errors.Is(s.failed, errClosed) {
		s.mu.Unlock()
		return nil
	}
	// This mark is what proves later that the frame before it was finished.
	err := s.commitLocked(record{op: opEnd})
	if err == nil {
		err = s.syncLocked()
	}
	s.failed = errClosed
	s.mu.Unlock()

	close(s.quit)
	s.done.Wait()
	s.snapshots.Lock() // waits for a Snapshot
	defer s.snapshots.Unlock()
	s.mem.Close()
	return errors.Join(err, s.log.file.Close(), s.lock.Close())
}
