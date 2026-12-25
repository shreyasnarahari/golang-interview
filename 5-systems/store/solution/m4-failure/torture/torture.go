// Package torture is a part of the reference solution of milestone 4. It runs a store on a
// file system that fails, and compares what comes back with what was promised.
//
// Everything is decided by a seed and runs on one goroutine, so a failure can be repeated.
package torture

import (
	"errors"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"strconv"
	"syscall"

	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
	"golang-interview/5-systems/store/solution/m4-failure/faultfs"
)

// Store is a store on disk.
type Store interface {
	Get(key string) (core.Item, bool)
	Range(from, to string) iter.Seq2[string, core.Item]
	Set(key string, it core.Item) error
	Delete(key string) (bool, error)
	CompareAndSwap(key, old, new string) (bool, error)
	Snapshot() error
	Close() error
}

// Run is a sequence of lives. In each one, the store is opened, checked and used, and then
// the process is killed or the power fails.
type Run struct {
	Open  func(vfs.FS) (Store, error)
	Seed  uint64
	Lives int
	Ops   int // operations per life
	// Every is how often there is a Snapshot, in operations. There are random ones anyway.
	Every int
	// Cut is the operation of the file system at which the power fails in the first life.
	// With 0, that and other faults are random in every life.
	Cut int
	// CutOpen is for pairs of failures. If it is positive, the process is killed at Cut, and
	// then the power fails at the operation CutOpen of the next Open.
	CutOpen int
}

// state is what a key can hold.
type state struct {
	present bool
	value   string
}

func (s state) String() string {
	if !s.present {
		return "absent"
	}
	return strconv.Quote(s.value)
}

// expectation is what we know about a key.
type expectation struct {
	now state // the result of the last write that was acknowledged, or what a read returned
	// maybe has the results of later writes that returned an error. After a restart, each
	// of them is possible.
	maybe []state
}

type world struct {
	fs    *faultfs.FS
	rng   *rand.Rand
	store Store
	dead  []Store // from earlier lives, not closed
	keys  map[string]*expectation
	last  int // the last value that was written; every value is different
}

const keyCount = 6

// Do runs it and returns the first broken promise.
func (r Run) Do() error {
	w := &world{fs: faultfs.New(r.Seed), rng: rand.New(rand.NewPCG(r.Seed, 1)), keys: make(map[string]*expectation)}
	for i := range keyCount {
		w.keys[fmt.Sprintf("k%d", i)] = new(expectation)
	}
	// A process that was killed has no goroutines, but here they are still there. They can
	// do no harm, because their files are dead. At the end, get rid of them.
	defer func() {
		w.fs.Kill()
		for _, s := range w.dead {
			_ = s.Close()
		}
	}()
	for life := range r.Lives {
		if err := w.live(r, life); err != nil {
			return fmt.Errorf("seed %d, cut %d, %d, life %d: %w", r.Seed, r.Cut, r.CutOpen, life+1, err)
		}
	}
	return nil
}

func (w *world) live(r Run, life int) error {
	if r.Cut == 0 && w.rng.IntN(5) == 0 { // something goes wrong while it opens
		w.breakSomething(12)
		if s, err := r.Open(w.fs); err == nil {
			w.store = s
			if err := w.check(); err != nil {
				return err
			}
		}
		w.end()
		w.fs.Space(-1)
	}
	var err error
	if w.store, err = r.Open(w.fs); err != nil {
		return fmt.Errorf("nothing is damaged, and Open returns: %w", err)
	}
	if err := w.check(); err != nil {
		return err
	}
	if r.Cut > 0 && life == 0 {
		w.fs.CutAt(r.Cut)
	} else if r.Cut == 0 && w.rng.IntN(5) > 0 {
		w.breakSomething(3 * r.Ops)
	}
	for op := range r.Ops {
		if w.rng.IntN(12) == 0 || r.Every > 0 && (op+1)%r.Every == 0 {
			_ = w.store.Snapshot() // it may fail, and must not lose anything then
		} else if err := w.write(); err != nil {
			return err
		}
	}
	if r.CutOpen > 0 && life == 0 {
		w.bury()
		w.fs.Kill()
		w.fs.CutAt(r.CutOpen)
		if s, err := r.Open(w.fs); err == nil {
			w.store = s
			if err := w.check(); err != nil {
				return err
			}
		}
		w.bury()
		w.fs.PowerLoss()
		return nil
	}
	w.end()
	w.fs.Space(-1)
	return nil
}

// breakSomething lets one of the next operations fail.
func (w *world) breakSomething(within int) {
	n := 1 + w.rng.IntN(within)
	switch w.rng.IntN(6) {
	case 0, 1:
		w.fs.CutAt(n)
	case 2:
		w.fs.Fail(faultfs.Sync, 1+n/3, syscall.EIO)
	case 3:
		w.fs.Fail(faultfs.Write, 1+n/3, syscall.EIO)
	case 4:
		w.fs.Fail(faultfs.Any, n, syscall.EIO)
	case 5:
		w.fs.Space(int64(30 * n))
	}
}

// end ends a life in one of several ways.
func (w *world) end() {
	if w.store != nil && w.rng.IntN(3) == 0 {
		_ = w.store.Close()
	}
	w.bury()
	if w.rng.IntN(3) == 0 {
		w.fs.Kill()
	} else {
		w.fs.PowerLoss()
	}
}

func (w *world) bury() {
	if w.store != nil {
		w.dead = append(w.dead, w.store)
		w.store = nil
	}
}

// write performs one random write, and notes what follows from its result.
func (w *world) write() error {
	key := fmt.Sprintf("k%d", w.rng.IntN(keyCount))
	x := w.keys[key]
	w.last++
	value := strconv.Itoa(w.last)
	var err error
	var after state
	switch w.rng.IntN(5) {
	case 0:
		var ok bool
		if ok, err = w.store.Delete(key); err == nil && ok != x.now.present {
			return fmt.Errorf("Delete(%s) = %t, and the key was %v", key, ok, x.now)
		}
	case 1:
		var ok bool
		if ok, err = w.store.CompareAndSwap(key, x.now.value, value); err == nil && ok != x.now.present {
			return fmt.Errorf("CompareAndSwap(%s, %q) = %t, and the key was %v", key, x.now.value, ok, x.now)
		}
		if x.now.present {
			after = state{true, value}
		}
	default:
		after = state{true, value}
		err = w.store.Set(key, core.Item{Value: value})
	}
	if err == nil {
		*x = expectation{now: after}
	} else {
		x.maybe = append(x.maybe, after)
	}
	if got := w.get(key); got != x.now {
		return fmt.Errorf("%s is %v after a write that returned %v; want %v", key, got, err, x.now)
	}
	return nil
}

func (w *world) get(key string) state {
	it, ok := w.store.Get(key)
	return state{ok, it.Value}
}

// check compares a store that was just opened with what is possible. What it reads is
// certain from then on.
func (w *world) check() error {
	ranged := make(map[string]state)
	for key, it := range w.store.Range("", "") {
		ranged[key] = state{true, it.Value}
	}
	for i := range keyCount {
		key := fmt.Sprintf("k%d", i)
		x, got := w.keys[key], w.get(key)
		if got != x.now && !slices.Contains(x.maybe, got) {
			return fmt.Errorf("%s is %v after a restart; it was %v for certain, and possibly one of %v", key, got, x.now, x.maybe)
		}
		if ranged[key] != got {
			return fmt.Errorf("%s is %v for Get and %v for Range", key, got, ranged[key])
		}
		delete(ranged, key)
		*x = expectation{now: got}
	}
	if len(ranged) > 0 {
		return fmt.Errorf("keys that nobody has written: %v", ranged)
	}
	return nil
}

// Many runs with different seeds and returns all broken promises, up to a few.
func Many(open func(vfs.FS) (Store, error), first uint64, runs int) error {
	var errs []error
	for i := range runs {
		if err := (Run{Open: open, Seed: first + uint64(i), Lives: 4, Ops: 25}).Do(); err != nil {
			if errs = append(errs, err); len(errs) == 3 {
				break
			}
		}
	}
	return errors.Join(errs...)
}
