// Package durable is the store of milestone 3 after milestone 5: writes that come at the
// same time share one sync.
//
// The state is in memory, in a core.Store. Every change is a record in a log, which is
// synced before the change becomes visible. One goroutine, the committer, owns the log. It
// takes all writes that are waiting, writes them to the log together, syncs once, applies
// them, and answers. While it syncs, the next ones gather. So the more clients there are,
// the more writes one sync pays for, and nobody ever waits for company.
//
// A snapshot replaces the logs before it:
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

	snapshots sync.Mutex // held during a Snapshot

	requests chan *request
	stopped  chan struct{} // closed when the committer has ended
	closing  sync.Once
	closed   error // result of Close

	// Only the committer uses these, after Open.
	log    *log
	failed error // why writes are refused, or nil
	batch  batch
}

// request is something that the committer has to do, and its result.
type request struct {
	kind kind
	key  string
	item core.Item // for a swap, only the value counts
	old  string

	ok       bool
	err      error
	snapshot uint64 // for a rotation: the number of the first frame after items
	items    iter.Seq2[string, core.Item]
	done     chan struct{}
}

type kind int

const (
	set kind = iota
	del
	swap
	rotate
	stop
)

const (
	// maxBatch and maxBatchBytes limit how much one write waits for others.
	maxBatch      = 512
	maxBatchBytes = 1 << 20
)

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
	s := &Store{fs: opts.FS, dir: dir, opts: opts, lock: lock, mem: core.New(),
		requests: make(chan *request, maxBatch), stopped: make(chan struct{})}
	if err := s.recover(); err != nil {
		s.mem.Close()
		return nil, errors.Join(err, lock.Close())
	}
	go s.commitLoop()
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
	_, err := s.do(&request{kind: set, key: key, item: it})
	return err
}

// SetLater starts a Set, and returns without waiting for its end. The function that it
// returns waits, and has the result. Until then, nobody knows whether the write happens.
//
// Writes that one goroutine starts happen in that order. So it can start many, and they
// share a sync.
func (s *Store) SetLater(key string, it core.Item) (wait func() error) {
	r := &request{kind: set, key: key, item: it}
	if err := s.start(r); err != nil {
		return func() error { return err }
	}
	return func() error {
		_, err := s.finished(r)
		return err
	}
}

// Delete works like the method of core.Store.
func (s *Store) Delete(key string) (bool, error) { return s.do(&request{kind: del, key: key}) }

// CompareAndSwap works like the method of core.Store.
func (s *Store) CompareAndSwap(key, old, new string) (bool, error) {
	return s.do(&request{kind: swap, key: key, old: old, item: core.Item{Value: new}})
}

// do hands r to the committer and waits for the result.
func (s *Store) do(r *request) (bool, error) {
	if err := s.start(r); err != nil {
		return false, err
	}
	return s.finished(r)
}

// start hands r to the committer.
func (s *Store) start(r *request) error {
	r.done = make(chan struct{})
	select {
	case s.requests <- r:
		return nil
	case <-s.stopped:
		return errClosed
	}
}

// finished waits for the result of r.
func (s *Store) finished(r *request) (bool, error) {
	select {
	case <-r.done:
		return r.ok, r.err
	case <-s.stopped:
	}
	// The committer has ended. It may have answered just before.
	select {
	case <-r.done:
		return r.ok, r.err
	default:
		return false, errClosed
	}
}

// commitLoop is the committer.
func (s *Store) commitLoop() {
	defer close(s.stopped)
	var tick <-chan time.Time
	if s.opts.SyncEvery > 0 { // twice per interval, so that no write is older than that
		ticker := time.NewTicker(max(s.opts.SyncEvery/2, 1))
		defer ticker.Stop()
		tick = ticker.C
	}
	for {
		select {
		case <-tick:
			if s.log.durable != s.log.next-1 {
				_ = s.sync() // the next write reports it
			}
		case r := <-s.requests:
			last := s.gather(r)
			s.commit()
			switch {
			case last == nil:
			case last.kind == rotate:
				last.snapshot, last.items, last.err = s.rotate()
				close(last.done)
			case last.kind == stop:
				last.err = s.end()
				close(last.done)
				return
			}
		}
	}
}

// gather puts r and what is waiting behind it into the batch, but does not wait for more. A
// request that is not a write ends the batch, and is returned.
func (s *Store) gather(r *request) (last *request) {
	s.batch.reset()
	size := 0
	for {
		if r.kind == rotate || r.kind == stop {
			return r
		}
		s.batch.add(r, s.mem)
		if size += len(r.key) + len(r.item.Value); len(s.batch.requests) == maxBatch || size >= maxBatchBytes {
			return nil
		}
		select {
		case r = <-s.requests:
		default:
			return nil
		}
	}
}

// batch is a group of writes that are committed together. They still happen one after the
// other: each one sees what those before it have done.
type batch struct {
	requests []*request
	records  []record
	changed  map[string]record // the last change of each key in this batch
}

func (b *batch) reset() {
	clear(b.requests) // lets go of the values
	clear(b.records)
	b.requests, b.records = b.requests[:0], b.records[:0]
	if b.changed == nil {
		b.changed = make(map[string]record)
	}
	clear(b.changed)
}

// get returns what is under key after the writes that are in the batch already.
func (b *batch) get(key string, mem *core.Store) (core.Item, bool) {
	r, ok := b.changed[key]
	if !ok {
		return mem.Get(key)
	}
	if r.op == opDelete || r.op == opSetUntil && !time.Now().Before(r.item.Expires) {
		return core.Item{}, false
	}
	return r.item, true
}

// add decides what r does. Its result counts only if the batch gets to the disk.
func (b *batch) add(r *request, mem *core.Store) {
	b.requests = append(b.requests, r)
	rec := setRecord(r.key, r.item)
	switch r.kind {
	case del:
		if _, r.ok = b.get(r.key, mem); !r.ok {
			return
		}
		rec = record{op: opDelete, key: r.key}
	case swap:
		it, ok := b.get(r.key, mem)
		if r.ok = ok && it.Value == r.old; !r.ok {
			return
		}
		it.Value = r.item.Value
		rec = setRecord(r.key, it)
	}
	b.records = append(b.records, rec)
	b.changed[r.key] = rec
}

// commit writes the batch to the log and then to mem, and answers.
func (s *Store) commit() {
	err := s.write(s.batch.records)
	if err == nil {
		// From here on, others can see it. So it had to be durable before.
		for _, r := range s.batch.records {
			r.apply(s.mem)
		}
	}
	for _, r := range s.batch.requests {
		// After an error, a result without a write is worth nothing either: it can come from
		// what a write before it in the same batch would have done.
		if err != nil {
			r.ok, r.err = false, err
		}
		close(r.done)
	}
}

// write writes records to the log and syncs it, if it has to.
func (s *Store) write(records []record) error {
	if s.failed != nil {
		return s.failed
	}
	if len(records) == 0 {
		return nil
	}
	broken, err := s.log.append(records)
	if broken {
		s.fail(err)
	}
	if err != nil || s.opts.SyncEvery > 0 {
		return err
	}
	return s.sync()
}

// sync makes the log durable. It is not tried again after an error: the system may have
// dropped what it could not write, and would then report a success for nothing.
func (s *Store) sync() error {
	if s.failed != nil {
		return s.failed
	}
	if err := s.log.sync(); err != nil {
		s.fail(err)
		return s.failed
	}
	return nil
}

func (s *Store) fail(err error) {
	s.failed = fmt.Errorf("durable: no writes are possible until the store is opened again: %w", err)
}

// Snapshot writes the current state to disk and removes what it replaces. If it returns an
// error, nothing is lost, and it can be called again.
func (s *Store) Snapshot() error {
	s.snapshots.Lock()
	defer s.snapshots.Unlock()
	r := &request{kind: rotate}
	if _, err := s.do(r); err != nil {
		return err
	}
	n, items := r.snapshot, r.items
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
	// A log that is not the last one has to be complete.
	if err := s.sync(); err != nil {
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
		s.fail(err)
		return 0, nil, err
	}
	_ = s.log.file.Close()
	s.log = next
	return n, s.mem.Range("", ""), nil
}

// end writes the mark that proves later that the frame before it was finished.
func (s *Store) end() error {
	err := s.write([]record{{op: opEnd}})
	if err == nil {
		err = s.sync()
	}
	return errors.Join(err, s.log.file.Close())
}

// Close makes every write durable and closes the store. Afterwards, writes return an error.
func (s *Store) Close() error {
	s.closing.Do(func() {
		_, err := s.do(&request{kind: stop})
		<-s.stopped
		s.snapshots.Lock() // waits for a Snapshot
		defer s.snapshots.Unlock()
		s.mem.Close()
		s.closed = errors.Join(err, s.lock.Close())
	})
	return s.closed
}
