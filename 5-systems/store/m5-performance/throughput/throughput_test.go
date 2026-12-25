// Package throughput checks whether the store does what milestone 5 is about. It measures
// against a disk that needs the same time for every sync, so the results do not depend on
// the machine. It has no code of its own: what is tested are your m1-core, m2-server and
// m3-durability.
package throughput

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang-interview/5-systems/store/harness/client"
	"golang-interview/5-systems/store/harness/vfs"
	core "golang-interview/5-systems/store/m1-core"
	server "golang-interview/5-systems/store/m2-server"
	durable "golang-interview/5-systems/store/m3-durability"
	"golang-interview/5-systems/store/solution/m4-failure/faultfs"
)

const syncTime = 4 * time.Millisecond

// disk is a file system in memory on which a sync takes syncTime.
type disk struct {
	*faultfs.FS
	syncs atomic.Int64
}

type diskFile struct {
	vfs.File
	disk *disk
}

func (d *disk) wrap(f vfs.File, err error) (vfs.File, error) {
	if err != nil {
		return nil, err
	}
	return diskFile{f, d}, nil
}

func (d *disk) Create(name string) (vfs.File, error) { return d.wrap(d.FS.Create(name)) }
func (d *disk) Append(name string) (vfs.File, error) { return d.wrap(d.FS.Append(name)) }

func (f diskFile) Sync() error {
	time.Sleep(syncTime)
	f.disk.syncs.Add(1)
	return f.File.Sync()
}

func open(t *testing.T) (*durable.Store, *disk) {
	t.Helper()
	d := &disk{FS: faultfs.New(1)}
	s, err := durable.Open("/db", durable.Options{FS: d})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	d.syncs.Store(0)
	return s, d
}

// Writes that come at the same time share a sync.
func TestWritersShareSyncs(t *testing.T) {
	s, d := open(t)
	const clients, each = 50, 10
	begin := time.Now()
	var wg sync.WaitGroup
	for c := range clients {
		wg.Go(func() {
			for i := range each {
				if err := s.Set(strconv.Itoa(c), core.Item{Value: strconv.Itoa(i)}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	took, syncs := time.Since(begin), d.syncs.Load()
	t.Logf("%d writes in %v with %d syncs", clients*each, took, syncs)
	if syncs > clients*each/5 {
		t.Errorf("%d writes by %d clients took %d syncs; want at most a fifth of that", clients*each, clients, syncs)
	}
	if syncs < each {
		t.Errorf("%d writes one after the other took %d syncs; each of them has to be durable before the next begins", each, syncs)
	}
}

// One client alone has nobody to share with, and must not wait for anybody either.
func TestNobodyWaitsForCompany(t *testing.T) {
	s, d := open(t)
	const writes = 60
	begin := time.Now()
	for i := range writes {
		if err := s.Set("k", core.Item{Value: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	took, syncs := time.Since(begin), d.syncs.Load()
	if syncs != writes {
		t.Errorf("%d writes of one client took %d syncs", writes, syncs)
	}
	perSync := time.Duration(0) // what this machine really needs for the sleep
	for range 20 {
		start := time.Now()
		time.Sleep(syncTime)
		perSync += time.Since(start) / 20
	}
	if limit := writes*perSync*5/4 + 50*time.Millisecond; took > limit {
		t.Errorf("%d writes of one client took %v; the syncs alone need %v", writes, took, writes*perSync)
	}
}

// In a batch, each write sees what the ones before it have done.
func TestSwapsInABatch(t *testing.T) {
	s, _ := open(t)
	if err := s.Set("n", core.Item{Value: "0"}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var won atomic.Int64
	for round := range 20 {
		for range 20 {
			wg.Go(func() {
				ok, err := s.CompareAndSwap("n", strconv.Itoa(round), strconv.Itoa(round+1))
				if err != nil {
					t.Error(err)
				}
				if ok {
					won.Add(1)
				}
			})
		}
		wg.Wait()
	}
	if it, _ := s.Get("n"); it.Value != "20" || won.Load() != 20 {
		t.Errorf("of 20 clients that swap the same value, one can win. After 20 rounds, %d have won, and n = %s", won.Load(), it.Value)
	}
	for round := range 20 {
		_ = s.Set("d", core.Item{Value: "x"})
		won.Store(0)
		for range 20 {
			wg.Go(func() {
				if ok, _ := s.Delete("d"); ok {
					won.Add(1)
				}
			})
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Fatalf("round %d: %d clients have deleted the same key", round, won.Load())
		}
	}
}

// If the sync fails, everybody in the batch has to hear about it, also those who did not
// write. An answer like "somebody else has that key now" would come from a write that never
// happened.
func TestABatchThatFails(t *testing.T) {
	for seed := range 20 {
		s, d := open(t)
		if err := s.Set("k", core.Item{Value: "old"}); err != nil {
			t.Fatal(err)
		}
		d.Fail(faultfs.Sync, 2, syscall.EIO)
		var wg sync.WaitGroup
		wg.Go(func() { _ = s.Set("other", core.Item{}) }) // the first sync, in which the others gather
		time.Sleep(syncTime / 4)
		var good atomic.Int64
		for c := range 30 {
			wg.Go(func() {
				ok, err := s.CompareAndSwap("k", "old", fmt.Sprint(seed, c))
				if err == nil && ok {
					good.Add(1)
				}
				if it, _ := s.Get("k"); err == nil && !ok && it.Value == "old" {
					t.Errorf("CompareAndSwap says that k is not old, and it is still old")
				}
			})
		}
		wg.Wait()
		it, _ := s.Get("k")
		if changed := it.Value != "old"; changed != (good.Load() == 1) || good.Load() > 1 {
			t.Fatalf("%d clients have swapped, and k = %q", good.Load(), it.Value)
		}
	}
}

func serve(t *testing.T) (*client.Conn, *disk, string) {
	t.Helper()
	s, d := open(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := server.New(s, server.DefaultConfig())
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Shutdown(t.Context()) })
	c, err := client.Dial(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c, d, ln.Addr().String()
}

// This one is a suggestion and not a requirement of SPEC.md: a pipeline of writes is one
// more group that can share a sync. If you chose other improvements, it is skipped.
func TestPipelineSharesSyncs(t *testing.T) {
	c, d, addr := serve(t)
	const n = 100
	for i := range n {
		c.Send("SET", "k", strconv.Itoa(i))
	}
	if err := c.Flush(); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if got, err := c.Receive(); got != "OK" || err != nil {
			t.Fatalf("reply %d is %q, %v", i, got, err)
		}
	}
	if syncs := d.syncs.Load(); syncs >= n {
		t.Skipf("a pipeline of %d writes took %d syncs", n, syncs)
	}
	if got, _ := c.Do("GET", "k"); got != strconv.Itoa(n-1) {
		t.Errorf("after a pipeline of writes, k = %s; want %d", got, n-1)
	}

	// Commands of one client still happen in order, and are answered in order.
	c.Send("SET", "a", "1")
	c.Send("GET", "a")
	c.Send("SET", "a", "2", "EX", "nonsense")
	c.Send("SET", "a", "3")
	c.Send("CAS", "a", "3", "4")
	c.Send("SET", "b")
	c.Send("SET", "b", "5")
	c.Send("DEL", "a", "b")
	if err := c.Flush(); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"OK", "1", "error", "OK", "1", "error", "OK", "2"} {
		got, err := c.Receive()
		if _, bad := errors.AsType[client.Error](err); bad {
			got = "error"
		}
		if got != want {
			t.Errorf("reply %d is %q, %v; want %q", i, got, err, want)
		}
	}

	// What was executed is answered, also if nonsense comes after it.
	nc, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = nc.Close() }()
	_ = nc.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(nc, "SET a 1\r\nSET a 2\r\n*x\r\n"); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(nc); !strings.HasPrefix(string(got), "+OK\r\n+OK\r\n-ERR") {
		t.Errorf("two writes and nonsense: %q, %v; want OK, OK, and an error", got, err)
	}

	// A reply that says OK is still a promise.
	d.Fail(faultfs.Sync, 1, syscall.EIO)
	c.Send("SET", "x", "1")
	c.Send("SET", "y", "1")
	_ = c.Flush()
	for range 2 {
		if got, err := c.Receive(); err == nil {
			t.Errorf("the sync has failed, and the reply is %q", got)
		}
	}
}
