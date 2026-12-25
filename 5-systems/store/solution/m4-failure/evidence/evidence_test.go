// Package evidence is the reference solution of the second part of milestone 4.
//
// The simulated power losses are in package torture. Here are the tests that use it, and
// those that kill a real process.
package evidence

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang-interview/5-systems/store/harness/client"
	"golang-interview/5-systems/store/harness/process"
	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
	durable "golang-interview/5-systems/store/m3-durability"
	"golang-interview/5-systems/store/solution/m4-failure/faultfs"
	"golang-interview/5-systems/store/solution/m4-failure/torture"
)

func TestMain(m *testing.M) { process.Main(m) }

// number returns a number from the environment. `make store-crash` sets them high.
func number(t *testing.T, name string, normal int) int {
	s := os.Getenv(name)
	if s == "" {
		return normal
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		t.Fatalf("%s=%q is not a positive number", name, s)
	}
	return n
}

func open(fsys vfs.FS) (torture.Store, error) {
	s, err := durable.Open("/db", durable.Options{FS: fsys})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// TestPowerLoss runs random lives with random faults. STORE_SEED repeats a run.
func TestPowerLoss(t *testing.T) {
	runs := number(t, "STORE_LOSSES", 300)
	first := uint64(number(t, "STORE_SEED", 1+int(rand.Uint32())))
	if err := torture.Many(open, first, runs); err != nil {
		t.Error(err)
	}
}

// TestPowerLossAtEveryMoment does not depend on luck: it tries each operation.
func TestPowerLossAtEveryMoment(t *testing.T) {
	for cut := 1; cut <= 60; cut++ {
		for seed := range uint64(8) {
			if err := (torture.Run{Open: open, Seed: seed, Lives: 2, Ops: 20, Every: 6, Cut: cut}).Do(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// TestDamage flips one bit. The store was closed, so nothing can pass as unfinished: either
// Open reports the damage, or everything is there.
func TestDamage(t *testing.T) {
	build := func() *faultfs.FS {
		fsys := faultfs.New(1)
		s, err := open(fsys)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 10 {
			if err := s.Set(strconv.Itoa(i), core.Item{Value: "value"}); err != nil {
				t.Fatal(err)
			}
			if i == 4 {
				if err := s.Snapshot(); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		return fsys
	}
	names, err := build().ReadDir("/db")
	if err != nil {
		t.Fatal(err)
	}
	seed := rand.Uint64()
	rng := rand.New(rand.NewPCG(seed, 0))
	for range 500 {
		fsys := build()
		name, bit := filepath.Join("/db", names[rng.IntN(len(names))]), -1
		if err := fsys.Change(name, func(b []byte) []byte {
			if len(b) > 0 {
				bit = rng.IntN(8 * len(b))
				b[bit/8] ^= 1 << (bit % 8)
			}
			return b
		}); err != nil {
			t.Fatal(err)
		}
		s, err := open(fsys)
		if errors.Is(err, durable.ErrCorrupt) {
			continue
		}
		if err != nil {
			t.Fatalf("seed %d, bit %d of %s: %v; want ErrCorrupt", seed, bit, name, err)
		}
		for i := range 10 {
			if it, _ := s.Get(strconv.Itoa(i)); it.Value != "value" {
				t.Fatalf("seed %d, bit %d of %s: Open is silent, and key %d is %q", seed, bit, name, i, it.Value)
			}
		}
	}
}

// writer is a client that counts upwards. It survives the processes that it talks to.
type writer struct {
	name    string
	next    int
	acked   map[string]int // by key: the last value that the server has confirmed
	pending map[string]int // the value that was sent, and for which no answer came
}

// run writes until the connection breaks. Values go to a few keys in turn.
func (w *writer) run(addr string) error {
	c, err := client.Dial(addr)
	if err != nil {
		return nil // killed already
	}
	defer func() { _ = c.Close() }()
	for {
		w.next++
		key := fmt.Sprintf("%s.%d", w.name, w.next%3)
		w.pending[key] = w.next
		if _, err := c.Do("SET", key, strconv.Itoa(w.next)); err != nil {
			if _, ok := errors.AsType[client.Error](err); ok {
				return err // the server is alive and refuses
			}
			return nil
		}
		w.acked[key] = w.next
		delete(w.pending, key)
	}
}

func (w *writer) check(addr string) error {
	c, err := client.Dial(addr)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	for i := range 3 {
		key := fmt.Sprintf("%s.%d", w.name, i)
		s, err := c.Do("GET", key)
		if err != nil && !errors.Is(err, client.ErrNil) {
			return err
		}
		got, _ := strconv.Atoi(s)
		if maybe, ok := w.pending[key]; got != w.acked[key] && (!ok || got != maybe) {
			return fmt.Errorf("%s = %d; %d was acknowledged, and %d was in progress", key, got, w.acked[key], maybe)
		}
		w.acked[key] = got // whoever has read it may rely on it
		delete(w.pending, key)
	}
	return nil
}

// TestKill kills the real process at random moments. That shows that nothing is only in the
// memory of the process. It does not show that anything is on the disk: the pages that were
// written and not synced belong to the kernel, and it survives.
func TestKill(t *testing.T) {
	kills := number(t, "STORE_KILLS", 12)
	const stores = 4
	for i := range stores {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			seed := rand.Uint64()
			rng := rand.New(rand.NewPCG(seed, 0))
			dir := t.TempDir()
			var writers []*writer
			for w := range 3 {
				writers = append(writers, &writer{name: strconv.Itoa(w), acked: make(map[string]int), pending: make(map[string]int)})
			}
			for kill := 0; kill <= (kills-1)/stores; kill++ {
				p := process.Start(t, "-dir", dir, "-snapshot-every", "15ms")
				for _, w := range writers {
					if err := w.check(p.Addr); err != nil {
						t.Fatalf("seed %d, after %d kills: %v", seed, kill, err)
					}
				}
				var wg sync.WaitGroup
				for _, w := range writers {
					wg.Go(func() {
						if err := w.run(p.Addr); err != nil {
							t.Errorf("seed %d, after %d kills: %v", seed, kill, err)
						}
					})
				}
				time.Sleep(time.Duration(rng.IntN(60_000)) * time.Microsecond)
				p.Kill()
				wg.Wait()
			}
			total := writers[0].next + writers[1].next + writers[2].next
			t.Logf("%d writes in %d lives", total, (kills-1)/stores+1)
			if total < 3*kills/stores {
				t.Errorf("only %d writes; the test has hardly tried anything", total)
			}
		})
	}
}

// TestTerminate ends the process in an orderly way, under load.
func TestTerminate(t *testing.T) {
	dir := t.TempDir()
	w := &writer{name: "w", acked: make(map[string]int), pending: make(map[string]int)}
	p := process.Start(t, "-dir", dir, "-sync-every", "1h") // so that the end has to sync
	done := make(chan error, 1)
	go func() { done <- w.run(p.Addr) }()
	time.Sleep(50 * time.Millisecond)
	if err := p.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(p.Wait(), <-done); err != nil {
		t.Error(err)
	}
	if w.next < 2 {
		t.Error("there was no load")
	}
	if err := w.check(process.Start(t, "-dir", dir).Addr); err != nil {
		t.Error(err)
	}
}
