package quotes

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os/signal"
	"sync"
	"syscall"
)

// This file is given. It turns the package into a program.

// Main runs the service with the given arguments and returns the exit code. It prints
// the addresses of its listeners on stdout, and logs to stderr.
func Main(args []string, stdout, stderr io.Writer) int {
	cfg := DefaultConfig()
	flags := flag.NewFlagSet("quotes", flag.ContinueOnError)
	flags.SetOutput(stderr)
	public := flags.String("public", "localhost:8080", "`address` for clients")
	admin := flags.String("admin", "localhost:8081", "`address` for operators")
	flags.StringVar(&cfg.Upstream, "upstream", "http://localhost:9090", "`URL` of the price service")
	flags.DurationVar(&cfg.ReadHeaderTimeout, "read-header-timeout", cfg.ReadHeaderTimeout, "")
	flags.DurationVar(&cfg.RequestTimeout, "request-timeout", cfg.RequestTimeout, "")
	flags.DurationVar(&cfg.AttemptTimeout, "attempt-timeout", cfg.AttemptTimeout, "")
	flags.IntVar(&cfg.MaxInFlight, "max-in-flight", cfg.MaxInFlight, "")
	flags.DurationVar(&cfg.ReadyDelay, "ready-delay", cfg.ReadyDelay, "")
	flags.DurationVar(&cfg.DrainTimeout, "drain-timeout", cfg.DrainTimeout, "")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	audit := &printedAudit{out: stdout}
	cfg.Audit, cfg.Log = audit, slog.New(slog.NewJSONHandler(stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	err := func() error {
		pub, err := net.Listen("tcp", *public)
		if err != nil {
			return err
		}
		adm, err := net.Listen("tcp", *admin)
		if err != nil {
			return errors.Join(err, pub.Close())
		}
		fmt.Fprintf(stdout, "public %s admin %s\n", pub.Addr(), adm.Addr())
		return Run(ctx, cfg, pub, adm)
	}()
	if err != nil {
		cfg.Log.Error("stopped", "error", err)
		return 1
	}
	return 0
}

// printedAudit counts what is recorded and prints the number at the end. It stands for a
// database. The symbol PANIC makes it panic, so that the tests can see what happens.
type printedAudit struct {
	out    io.Writer
	mu     sync.Mutex
	count  int
	closed bool
}

func (a *printedAudit) Record(symbol string) error {
	if symbol == "PANIC" {
		panic("the audit log is on fire")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("audit: closed")
	}
	a.count++
	return nil
}

func (a *printedAudit) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("audit: closed twice")
	}
	a.closed = true
	_, err := fmt.Fprintf(a.out, "audit closed with %d records\n", a.count)
	return err
}
