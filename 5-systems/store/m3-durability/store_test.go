package durable

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang-interview/5-systems/store/harness/history"
	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
	"golang-interview/5-systems/store/solution/m4-failure/faultfs"
	"golang-interview/5-systems/store/solution/m4-failure/torture"
)

const dir = "/db"

func openOn(t testing.TB, fsys vfs.FS, opts Options) *Store {
	t.Helper()
	opts.FS = fsys
	s, err := Open(dir, opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func forever(v string) core.Item { return core.Item{Value: v} }

// contents returns all that is in the store, as key=value.
func contents(s *Store) string {
	var b strings.Builder
	for key, it := range s.Range("", "") {
		fmt.Fprintf(&b, "%s=%s ", key, it.Value)
	}
	return strings.TrimSpace(b.String())
}

// files returns the sizes of all files.
func files(t testing.TB, fsys *faultfs.FS) map[string]int {
	t.Helper()
	names, err := fsys.ReadDir(dir)
	must(t, err)
	sizes := make(map[string]int)
	for _, name := range names {
		must(t, fsys.Change(filepath.Join(dir, name), func(b []byte) []byte {
			sizes[name] = len(b)
			return b
		}))
	}
	return sizes
}

func TestRealFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not", "there", "yet")
	reopen := func(s *Store) *Store {
		t.Helper()
		if s != nil {
			must(t, s.Close())
		}
		s, err := Open(dir, Options{})
		must(t, err)
		return s
	}
	s := reopen(nil)
	end := time.Now().Add(time.Hour)
	far := time.Now().AddDate(280, 0, 0) // does not fit into nanoseconds since 1970
	must(t, s.Set("a", forever("1")))
	must(t, s.Set("", forever("no key")))
	must(t, s.Set("b\x00\n", forever(strings.Repeat("\xff\r\n", 100_000))))
	must(t, s.Set("end", core.Item{Value: "", Expires: end}))
	must(t, s.Set("far", core.Item{Value: "x", Expires: far}))
	must(t, s.Set("gone", forever("x")))
	if ok, err := s.Delete("gone"); !ok || err != nil {
		t.Errorf("Delete = %t, %v; want true", ok, err)
	}
	if ok, err := s.Delete("gone"); ok || err != nil {
		t.Errorf("the second Delete = %t, %v; want false", ok, err)
	}
	if ok, err := s.CompareAndSwap("a", "1", "2"); !ok || err != nil {
		t.Errorf("CompareAndSwap = %t, %v; want true", ok, err)
	}
	if ok, err := s.CompareAndSwap("a", "1", "3"); ok || err != nil {
		t.Errorf("CompareAndSwap with the wrong value = %t, %v; want false", ok, err)
	}
	if ok, err := s.CompareAndSwap("end", "", "z"); !ok || err != nil {
		t.Errorf("CompareAndSwap = %t, %v; want true", ok, err)
	}
	for _, when := range []string{"at first", "after a restart", "after a snapshot", "after both"} {
		switch when {
		case "after a restart", "after both":
			s = reopen(s)
		case "after a snapshot":
			must(t, s.Snapshot())
			must(t, s.Snapshot())
		}
		if n := s.Len(); n != 5 {
			t.Errorf("%s: Len() = %d; want 5", when, n)
		}
		for key, want := range map[string]core.Item{
			"a": forever("2"), "": forever("no key"), "b\x00\n": forever(strings.Repeat("\xff\r\n", 100_000)),
			"end": {Value: "z", Expires: end}, "far": {Value: "x", Expires: far},
		} {
			if got, ok := s.Get(key); !ok || got.Value != want.Value || !got.Expires.Equal(want.Expires) {
				t.Errorf("%s: Get(%q) = %.20q until %v, %t; want %.20q until %v", when, key, got.Value, got.Expires, ok, want.Value, want.Expires)
			}
		}
	}
	must(t, s.Close())
	must(t, s.Close())
	if err := s.Set("a", forever("3")); err == nil {
		t.Error("Set after Close returned no error")
	}
}

// Invariant 9.
func TestOnlyOneAtATime(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, Options{})
	must(t, err)
	if _, err := Open(dir, Options{}); !errors.Is(err, vfs.ErrLocked) {
		t.Errorf("the second Open: %v; want vfs.ErrLocked", err)
	}
	must(t, s.Close())
	s, err = Open(dir, Options{})
	must(t, err)
	must(t, s.Close())
}

func tortured(fsys vfs.FS) (torture.Store, error) {
	s, err := Open(dir, Options{FS: fsys})
	if err != nil {
		return nil, err // not a Store that holds a nil pointer
	}
	return s, nil
}

// Invariants 1 to 7: the power fails during each single operation of the file system.
func TestPowerLossAtEveryMoment(t *testing.T) {
	for cut := 1; cut <= 150; cut++ {
		for seed := range uint64(4) {
			if err := (torture.Run{Open: tortured, Seed: seed, Lives: 3, Ops: 40, Every: 10, Cut: cut}).Do(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The same with pairs: the process is killed at one moment, and while the next one opens the
// store, the power fails at another.
func TestPowerLossWhileRecovering(t *testing.T) {
	for cut := 1; cut <= 24; cut++ {
		for second := 1; second <= 8; second++ {
			for seed := range uint64(20) { // the seed alone decides what a power loss leaves
				if err := (torture.Run{Open: tortured, Seed: seed, Lives: 2, Ops: 8, Every: 4, Cut: cut, CutOpen: second}).Do(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// Invariants 1 to 7 with all other faults. The error has the seed.
func TestRandomFaults(t *testing.T) {
	if err := torture.Many(tortured, rand.Uint64N(1<<40), 400); err != nil {
		t.Error(err)
	}
}

// Invariant 2, with a reader at the same time as the writer.
func TestWhatWasReadIsDurable(t *testing.T) {
	for seed := range uint64(300) {
		fsys := faultfs.New(seed)
		s := openOn(t, fsys, Options{})
		must(t, s.Set("n", forever("0")))
		fsys.CutAt(1 + int(seed%20))
		var done atomic.Bool
		var seen int
		var wg sync.WaitGroup
		wg.Go(func() {
			for !done.Load() {
				it, _ := s.Get("n")
				seen, _ = strconv.Atoi(it.Value)
			}
		})
		for i := 1; s.Set("n", forever(strconv.Itoa(i))) == nil; i++ {
		}
		done.Store(true)
		wg.Wait()
		fsys.PowerLoss()
		it, _ := openOn(t, fsys, Options{}).Get("n")
		if n, _ := strconv.Atoi(it.Value); n < seen {
			t.Fatalf("seed %d: a client has read %d, and after a power loss it is %d", seed, seen, n)
		}
	}
}

// Invariant 2 across processes: the first ends between a write and its sync, the second
// reads what the first has left, and then the power fails.
func TestWhatWasReadAfterARestartIsDurable(t *testing.T) {
	for _, fault := range []error{nil, syscall.EIO} { // the process is killed, or the sync fails
		for seed := range uint64(40) {
			fsys := faultfs.New(seed)
			s := openOn(t, fsys, Options{})
			must(t, s.Set("a", forever("1")))
			if fault == nil {
				fsys.CutAt(2)
			} else {
				fsys.Fail(faultfs.Sync, 1, fault)
			}
			if s.Set("b", forever("2")) == nil {
				t.Fatal("Set succeeded without a sync")
			}
			fsys.Kill()
			s = openOn(t, fsys, Options{})
			before := contents(s)
			must(t, s.Set("c", forever("3")))
			fsys.PowerLoss()
			if after := contents(openOn(t, fsys, Options{})); after != before+" c=3" {
				t.Fatalf("fault %v, seed %d: a client has read %s and written c=3, and after a power loss there is %s", fault, seed, before, after)
			}
		}
	}
}

// Invariant 6.
func TestNoWritesAfterAFailedSync(t *testing.T) {
	fsys := faultfs.New(1)
	s := openOn(t, fsys, Options{})
	must(t, s.Set("a", forever("1")))
	fsys.Fail(faultfs.Sync, 1, syscall.EIO)
	if err := s.Set("a", forever("2")); !errors.Is(err, syscall.EIO) {
		t.Errorf("Set while the sync fails: %v; want EIO", err)
	}
	if err := s.Set("b", forever("3")); err == nil {
		t.Error("a write was accepted after a failed sync")
	}
	if _, err := s.Delete("a"); err == nil {
		t.Error("a deletion was accepted after a failed sync")
	}
	if _, err := s.CompareAndSwap("a", "1", "4"); err == nil {
		t.Error("a swap was accepted after a failed sync")
	}
	if got := contents(s); got != "a=1" {
		t.Errorf("the store shows %q; want a=1, the last write without an error", got)
	}
	fsys.PowerLoss()
	s = openOn(t, fsys, Options{})
	must(t, s.Set("b", forever("5")))
	if it, _ := s.Get("b"); it.Value != "5" {
		t.Error("the store does not work after it was opened again")
	}
}

// A disk that is full is not the end. What is acknowledged later has to be durable too.
func TestDiskFull(t *testing.T) {
	for seed := range uint64(50) {
		fsys := faultfs.New(seed)
		s := openOn(t, fsys, Options{})
		want := ""
		write := func(key string) bool {
			if err := s.Set(key, forever("v")); err != nil {
				return false
			}
			want = strings.TrimSpace(want + " " + key + "=v")
			return true
		}
		fsys.Space(int64(200 + 7*seed))
		n := 0
		for write(fmt.Sprintf("a%03d", n)) {
			n++
		}
		if got := contents(s); got != want {
			t.Fatalf("seed %d: on a full disk, the store shows %q; want %q", seed, got, want)
		}
		_ = s.Snapshot()
		fsys.Space(-1)
		for i := range 5 {
			write(fmt.Sprintf("b%d", i))
		}
		fsys.PowerLoss()
		got := contents(openOn(t, fsys, Options{}))
		// The write that did not fit may be there, because it returned an error.
		if got != want && strings.Replace(got, fmt.Sprintf(" a%03d=v", n), "", 1) != want {
			t.Fatalf("seed %d: after a full disk and a power loss there is %q; want %q", seed, got, want)
		}
	}
}

// Invariant 3: the last record ends in the middle, at every possible place.
func TestTornRecord(t *testing.T) {
	for cut := 1; ; cut++ {
		fsys := faultfs.New(1)
		s := openOn(t, fsys, Options{})
		must(t, s.Set("a", forever("1")))
		before := files(t, fsys)
		must(t, s.Set("b", forever("2")))
		name, grown := "", 0
		for file, size := range files(t, fsys) {
			if d := size - before[file]; d > 0 {
				name, grown = file, d
			}
		}
		if cut > grown {
			if grown == 0 {
				t.Fatal("no file grows when a key is set")
			}
			return
		}
		fsys.Kill()
		must(t, fsys.Change(filepath.Join(dir, name), func(b []byte) []byte { return b[:len(b)-cut] }))
		s = openOn(t, fsys, Options{})
		if got := contents(s); got != "a=1" {
			t.Fatalf("%d bytes are missing: %q; want a=1", cut, got)
		}
		must(t, s.Set("c", forever("3"))) // does not come after the rest of b
		fsys.PowerLoss()
		if got := contents(openOn(t, fsys, Options{})); got != "a=1 c=3" {
			t.Fatalf("%d bytes were missing, and after another write there is %q; want a=1 c=3", cut, got)
		}
	}
}

// Invariant 4: any single bit in any file flips. Either Open reports it, or nothing is lost
// that anybody could still know about.
func TestFlippedBits(t *testing.T) {
	const keys = 12
	build := func(clean bool) (fsys *faultfs.FS, want string) {
		fsys = faultfs.New(1)
		s := openOn(t, fsys, Options{})
		for i := range keys {
			must(t, s.Set(fmt.Sprintf("k%02d", i), forever("old")))
			if i == keys/2 {
				must(t, s.Snapshot())
			}
		}
		want = contents(s)
		if clean {
			must(t, s.Close())
		} else {
			fsys.Kill()
		}
		return fsys, want
	}
	for _, clean := range []bool{true, false} {
		fsys, _ := build(clean)
		reported := 0
		for name, size := range files(t, fsys) {
			for bit := 0; bit < 8*size; bit += 3 {
				fsys, want := build(clean)
				must(t, fsys.Change(filepath.Join(dir, name), func(b []byte) []byte {
					b[bit/8] ^= 1 << (bit % 8)
					return b
				}))
				s, err := Open(dir, Options{FS: fsys})
				if errors.Is(err, ErrCorrupt) {
					reported++
					continue
				}
				if err != nil {
					t.Fatalf("%s, bit %d: %v; want ErrCorrupt", name, bit, err)
				}
				// The last record may look unfinished, unless the store was closed.
				last := strings.Replace(want, fmt.Sprintf(" k%02d=old", keys-1), "", 1)
				if got := contents(s); got != want && (clean || got != last) {
					t.Fatalf("%s, bit %d of %d, closed %t: Open is silent, and there is %q; want %q", name, bit, 8*size, clean, got, want)
				}
			}
		}
		if reported == 0 {
			t.Error("no flipped bit was reported")
		}
	}
}

// Invariant 4: a whole file is missing.
func TestMissingFile(t *testing.T) {
	build := func() *faultfs.FS {
		fsys := faultfs.New(1)
		s := openOn(t, fsys, Options{})
		must(t, s.Set("a", forever("1")))
		must(t, s.Snapshot())
		must(t, s.Set("b", forever("2")))
		must(t, s.Close())
		return fsys
	}
	for name, size := range files(t, build()) {
		if size == 0 {
			continue
		}
		fsys := build()
		must(t, fsys.Remove(filepath.Join(dir, name)))
		if s, err := Open(dir, Options{FS: fsys}); err == nil {
			if got := contents(s); got != "a=1 b=2" {
				t.Errorf("without %s, Open is silent, and there is %q", name, got)
			}
		} else if !errors.Is(err, ErrCorrupt) {
			t.Errorf("without %s: %v; want ErrCorrupt", name, err)
		}
	}
}

// Invariant 8, first half.
func TestSnapshotReplacesTheLog(t *testing.T) {
	fsys := faultfs.New(1)
	s := openOn(t, fsys, Options{})
	total := func() (n int) {
		for _, size := range files(t, fsys) {
			n += size
		}
		return n
	}
	for round := range 5 {
		for i := range 1000 {
			must(t, s.Set(strconv.Itoa(i%10), forever(fmt.Sprintf("%d %0100d", round, i))))
		}
		must(t, s.Snapshot())
		if n := total(); n > 5000 {
			t.Errorf("round %d: 10 items of 100 bytes take %d bytes after a Snapshot", round, n)
		}
	}
	want := contents(s)
	fsys.PowerLoss()
	if got := contents(openOn(t, fsys, Options{})); got != want {
		t.Errorf("after a restart, there is %.200q; want %.200q", got, want)
	}
}

// slowFS writes 20 MB per second.
type slowFS struct{ vfs.FS }
type slowFile struct{ vfs.File }

func (f slowFS) Create(name string) (vfs.File, error) { return slow(f.FS.Create(name)) }
func (f slowFS) Append(name string) (vfs.File, error) { return slow(f.FS.Append(name)) }

func slow(f vfs.File, err error) (vfs.File, error) {
	if err != nil {
		return nil, err
	}
	return slowFile{f}, nil
}

func (f slowFile) Write(b []byte) (int, error) {
	time.Sleep(time.Duration(len(b)) * 50 * time.Nanosecond)
	return f.File.Write(b)
}

// Invariant 8, second half.
func TestSnapshotDoesNotStopWriters(t *testing.T) {
	s := openOn(t, slowFS{faultfs.New(1)}, Options{})
	big := strings.Repeat("v", 100_000)
	for i := range 60 {
		must(t, s.Set(fmt.Sprintf("big%d", i), forever(big)))
	}
	done := make(chan struct{})
	begin := time.Now()
	go func() {
		defer close(done)
		if err := s.Snapshot(); err != nil {
			t.Error(err)
		}
	}()
	var longest time.Duration
	writes := 0
	for running := true; running; writes++ {
		select {
		case <-done:
			running = false
		default:
		}
		start := time.Now()
		must(t, s.Set("small", forever(strconv.Itoa(writes))))
		longest = max(longest, time.Since(start))
	}
	if took := time.Since(begin); longest > took/2 {
		t.Errorf("a write took %v while a Snapshot ran for %v (%d writes)", longest, took, writes)
	}
}

// A key that has expired while the store was closed must not show its older value.
func TestExpiryWhileClosed(t *testing.T) {
	for _, snapshot := range []bool{false, true} {
		fsys := faultfs.New(1)
		s := openOn(t, fsys, Options{})
		must(t, s.Set("k", forever("old")))
		must(t, s.Set("k", core.Item{Value: "new", Expires: time.Now().Add(30 * time.Millisecond)}))
		must(t, s.Set("other", forever("x")))
		if snapshot {
			must(t, s.Snapshot())
		}
		must(t, s.Close())
		time.Sleep(40 * time.Millisecond)
		if got := contents(openOn(t, fsys, Options{})); got != "other=x" {
			t.Errorf("snapshot %t: there is %q; want other=x, because k has expired", snapshot, got)
		}
	}
}

// Invariant 1 with SyncEvery.
func TestSyncEvery(t *testing.T) {
	const interval = 40 * time.Millisecond
	for seed := range uint64(10) {
		fsys := faultfs.New(seed)
		s := openOn(t, fsys, Options{SyncEvery: interval})
		before := fsys.Ops()
		for i := range 100 {
			must(t, s.Set(fmt.Sprintf("a%02d", i), forever("v")))
		}
		if n := fsys.Ops() - before; n > 150 {
			t.Errorf("100 writes at once took %d operations; there is no need to sync each one", n)
		}
		old := contents(s)
		time.Sleep(3 * interval)
		must(t, s.Set("b", forever("v")))
		all := contents(s)
		if seed%2 == 0 {
			fsys.Kill()
			if got := contents(openOn(t, fsys, Options{})); got != all {
				t.Errorf("seed %d: a killed process has lost something: %q; want %q", seed, got, all)
			}
			continue
		}
		fsys.PowerLoss()
		if got := contents(openOn(t, fsys, Options{})); got != old && got != all {
			t.Errorf("seed %d: after a power loss there is %q; want all that is older than %v: %q", seed, got, interval, old)
		}
	}
	// Close leaves nothing behind that is not durable.
	fsys := faultfs.New(1)
	s := openOn(t, fsys, Options{SyncEvery: time.Hour})
	must(t, s.Set("a", forever("1")))
	must(t, s.Close())
	fsys.PowerLoss()
	if got := contents(openOn(t, fsys, Options{})); got != "a=1" {
		t.Errorf("after Close and a power loss there is %q; want a=1", got)
	}
}

// Several clients at once, with snapshots in between, on real files.
func TestLinearizable(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, Options{})
	must(t, err)
	var rec history.Recorder
	stop := make(chan struct{})
	var snapshots, clients sync.WaitGroup
	snapshots.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				if err := s.Snapshot(); err != nil {
					t.Error(err)
				}
			}
		}
	})
	for c := range 5 {
		rng := rand.New(rand.NewPCG(uint64(c), 0))
		clients.Go(func() {
			last := ""
			for i := range 60 {
				key, value := []string{"a", "b"}[rng.IntN(2)], fmt.Sprintf("%d.%d", c, i)
				var err error
				switch rng.IntN(6) {
				case 0, 1:
					rec.Do(history.Op{Kind: history.Get, Key: key}, func(op *history.Op) {
						it, ok := s.Get(key)
						op.Value, op.OK, last = it.Value, ok, it.Value
					})
				case 2:
					rec.Do(history.Op{Kind: history.Set, Key: key, New: value}, func(*history.Op) { err = s.Set(key, forever(value)) })
				case 3:
					rec.Do(history.Op{Kind: history.Delete, Key: key}, func(op *history.Op) { op.OK, err = s.Delete(key) })
				default:
					rec.Do(history.Op{Kind: history.CompareAndSwap, Key: key, Old: last, New: value}, func(op *history.Op) {
						op.OK, err = s.CompareAndSwap(key, op.Old, value)
					})
				}
				if err != nil {
					t.Error(err)
				}
			}
		})
	}
	clients.Wait()
	close(stop)
	snapshots.Wait()
	if err := history.Check(rec.Ops()); err != nil {
		t.Error(err)
	}
	want := contents(s)
	must(t, s.Close())
	s, err = Open(dir, Options{})
	must(t, err)
	if got := contents(s); got != want {
		t.Errorf("after a restart there is %q; want %q", got, want)
	}
	must(t, s.Close())
}

// The order of the keys on disk must not matter to anybody.
func TestManyKeys(t *testing.T) {
	fsys := faultfs.New(1)
	s := openOn(t, fsys, Options{SyncEvery: time.Hour})
	var want []string
	for _, i := range rand.Perm(5000) {
		key := fmt.Sprintf("%05d", i)
		must(t, s.Set(key, forever(key)))
		want = append(want, key)
		if i == 2500 {
			must(t, s.Snapshot())
		}
	}
	slices.Sort(want)
	must(t, s.Close())
	var got []string
	for key := range openOn(t, fsys, Options{}).Range("", "") {
		got = append(got, key)
	}
	if !slices.Equal(got, want) {
		t.Errorf("there are %d keys after a restart; want %d in order", len(got), len(want))
	}
}
