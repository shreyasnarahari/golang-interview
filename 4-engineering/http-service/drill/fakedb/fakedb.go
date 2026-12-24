// Package fakedb is a database/sql driver for the drill. It has one table in memory,
// understands two statements, and can fail on request.
package fakedb

import (
	"cmp"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
)

// ErrBroken is the error of a connection that breaks.
var ErrBroken = errors.New("fakedb: connection lost")

// DB is the state behind the connections. Set the fields before you use the database.
type DB struct {
	FailInsert string // the symbol whose INSERT fails
	FailCommit bool
	FailAfter  int // a SELECT breaks after this many rows, if it is positive

	mu     sync.Mutex
	quotes map[string]int64
}

// Open returns a database with a pool of a single connection. Whoever does not give it
// back blocks everybody else.
func Open() (*sql.DB, *DB) {
	d := &DB{quotes: make(map[string]int64)}
	db := sql.OpenDB(connector{d})
	db.SetMaxOpenConns(1)
	return db, d
}

// Len returns the number of committed rows.
func (d *DB) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.quotes)
}

type connector struct{ d *DB }

func (c connector) Connect(context.Context) (driver.Conn, error) { return &conn{d: c.d}, nil }
func (c connector) Driver() driver.Driver                        { return nil }

type conn struct {
	d       *DB
	pending map[string]int64 // not nil in a transaction
}

func (c *conn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("fakedb: not supported") }
func (c *conn) Close() error                        { return nil }
func (c *conn) Begin() (driver.Tx, error)           { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *conn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.pending = make(map[string]int64)
	return c, nil
}

func (c *conn) Commit() error {
	defer func() { c.pending = nil }()
	if c.d.FailCommit {
		return ErrBroken
	}
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	maps.Copy(c.d.quotes, c.pending)
	return nil
}

func (c *conn) Rollback() error {
	c.pending = nil
	return nil
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if !strings.HasPrefix(query, "INSERT INTO quotes (symbol, cents) VALUES (?, ?)") || len(args) != 2 {
		return nil, fmt.Errorf("fakedb: cannot execute %q with %d arguments", query, len(args))
	}
	symbol, cents := args[0].Value.(string), args[1].Value.(int64)
	if symbol == c.d.FailInsert {
		return nil, ErrBroken
	}
	if c.pending != nil {
		c.pending[symbol] = cents
		return driver.RowsAffected(1), ctx.Err()
	}
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	c.d.quotes[symbol] = cents
	return driver.RowsAffected(1), nil
}

func (c *conn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if !strings.HasPrefix(query, "SELECT symbol, cents FROM quotes WHERE cents >= ?") || len(args) != 1 {
		return nil, fmt.Errorf("fakedb: cannot query %q with %d arguments", query, len(args))
	}
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	r := &rows{failAfter: c.d.FailAfter}
	for symbol, cents := range c.d.quotes {
		if cents >= args[0].Value.(int64) {
			r.list = append(r.list, row{symbol, cents})
		}
	}
	slices.SortFunc(r.list, func(a, b row) int { return cmp.Compare(a.symbol, b.symbol) })
	return r, nil
}

type row struct {
	symbol string
	cents  int64
}

type rows struct {
	list      []row
	next      int
	failAfter int
}

func (r *rows) Columns() []string { return []string{"symbol", "cents"} }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.failAfter > 0 && r.next == r.failAfter {
		return ErrBroken
	}
	if r.next == len(r.list) {
		return io.EOF
	}
	dest[0], dest[1] = r.list[r.next].symbol, r.list[r.next].cents
	r.next++
	return nil
}
