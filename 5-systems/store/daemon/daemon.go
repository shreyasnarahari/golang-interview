// Package daemon puts the milestones together. It is given. The program is cmd/stored, and
// the tests of milestone 4 start it as a process of its own.
package daemon

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof" // for the address in -debug
	"os/signal"
	"sync"
	"syscall"
	"time"

	core "golang-interview/5-systems/store/m1-core"
	server "golang-interview/5-systems/store/m2-server"
	durable "golang-interview/5-systems/store/m3-durability"
)

// volatile makes a core.Store a Backend. It has no errors to report.
type volatile struct{ *core.Store }

func (v volatile) Set(key string, it core.Item) error {
	v.Store.Set(key, it)
	return nil
}
func (v volatile) Delete(key string) (bool, error) { return v.Store.Delete(key), nil }
func (v volatile) CompareAndSwap(key, old, new string) (bool, error) {
	return v.Store.CompareAndSwap(key, old, new), nil
}

// Main runs the server until SIGTERM or SIGINT, and returns the exit code. When it is ready,
// it prints "listening on ADDRESS" to stdout.
func Main(args []string, stdout, stderr io.Writer) int {
	log := slog.New(slog.NewTextHandler(stderr, nil))
	cfg := server.DefaultConfig()
	flags := flag.NewFlagSet("stored", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "localhost:7379", "`address` for clients")
	dir := flags.String("dir", "", "`directory` for the data; without it, everything is only in memory")
	syncEvery := flags.Duration("sync-every", 0, "how much `time` a power loss may cost; 0 means that every write is synced")
	snapshotEvery := flags.Duration("snapshot-every", 5*time.Minute, "`time` between two snapshots")
	debug := flags.String("debug", "", "`address` for net/http/pprof")
	drain := flags.Duration("drain", 5*time.Second, "how much `time` a shutdown may take")
	flags.IntVar(&cfg.MaxConns, "max-conns", cfg.MaxConns, "clients at the same time")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if err := serve(cfg, *addr, *dir, *debug, *syncEvery, *snapshotEvery, *drain, stdout, log); err != nil {
		log.Error("stopped", "error", err)
		return 1
	}
	return 0
}

func serve(cfg server.Config, addr, dir, debug string, syncEvery, snapshotEvery, drain time.Duration, stdout io.Writer, log *slog.Logger) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	var backend server.Backend
	var background sync.WaitGroup
	if dir == "" {
		mem := core.New()
		defer mem.Close()
		backend = volatile{mem}
	} else {
		start := time.Now()
		disk, err := durable.Open(dir, durable.Options{SyncEvery: syncEvery})
		if err != nil {
			return err
		}
		log.Info("opened", "dir", dir, "keys", disk.Len(), "took", time.Since(start))
		// Only after the last command and the last snapshot.
		defer func() {
			if e := disk.Close(); e != nil && err == nil {
				err = e
			}
		}()
		background.Go(func() { snapshots(ctx, disk, snapshotEvery, log) })
		backend = disk
	}
	defer background.Wait()
	defer stop() // ends the snapshots, also if there was an error

	if debug != "" {
		ln, err := net.Listen("tcp", debug)
		if err != nil {
			return err
		}
		defer func() { _ = ln.Close() }()
		go func() { _ = http.Serve(ln, nil) }()
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := server.New(backend, cfg)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	fmt.Fprintf(stdout, "listening on %s\n", ln.Addr())

	select {
	case err := <-served:
		return errors.Join(errors.New("the listener is broken"), err)
	case <-ctx.Done():
	}
	// Not derived from ctx, which has ended.
	limit, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	if err := srv.Shutdown(limit); err != nil {
		log.Warn("some clients were cut off", "error", err)
	}
	return <-served
}

func snapshots(ctx context.Context, s *durable.Store, every time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.Snapshot(); err != nil {
				log.Error("snapshot", "error", err)
			}
		}
	}
}
