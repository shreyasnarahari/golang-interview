// Package drill holds the reference solutions.
package drill

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
)

// Profile is what a user can change.
type Profile struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   *int64 `json:"age"`
}

// field tells apart the three things that JSON can say about a field. UnmarshalJSON is
// called only if the field is there, also for null.
type field[T any] struct {
	present bool
	value   *T // nil for null
}

// UnmarshalJSON implements json.Unmarshaler.
func (f *field[T]) UnmarshalJSON(data []byte) error {
	f.present = true
	return json.Unmarshal(data, &f.value)
}

// ApplyPatch changes p as the JSON object in body says.
func ApplyPatch(p Profile, body []byte) (Profile, error) {
	var patch struct {
		Name  field[string] `json:"name"`
		Email field[string] `json:"email"`
		Age   field[int64]  `json:"age"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		return p, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return p, errors.New("drill: data after the JSON object")
	}
	// Everything is valid. Only now does anything change.
	set := func(dst *string, f field[string]) {
		if f.present {
			*dst = ""
			if f.value != nil {
				*dst = *f.value
			}
		}
	}
	set(&p.Name, patch.Name)
	set(&p.Email, patch.Email)
	if patch.Age.present {
		p.Age = patch.Age.value // a new pointer; the caller's number is not touched
	}
	return p, nil
}

// Row is one line of the status page.
type Row struct {
	Name   string
	Link   string
	Status func() (string, error)
}

// page is parsed once. html/template knows that .Link is in a URL, and the others are in
// text, and escapes each one in the right way.
var page = template.Must(template.New("status").Parse(`<ul>
{{range .}}<li><a href="{{.Link}}">{{.Name}}</a> {{call .Status}}</li>
{{end}}</ul>
`))

// WriteStatus writes the list. A template writes as it goes, so an error in the middle
// would leave half a page. The buffer keeps that from the client.
func WriteStatus(w io.Writer, rows []Row) error {
	var buf bytes.Buffer
	if err := page.Execute(&buf, rows); err != nil {
		return err
	}
	_, err := buf.WriteTo(w)
	return err
}

// Quote is a row of the table quotes(symbol, cents).
type Quote struct {
	Symbol string
	Cents  int64
}

const (
	insertQuote = `INSERT INTO quotes (symbol, cents) VALUES (?, ?)`
	selectAbove = `SELECT symbol, cents FROM quotes WHERE cents >= ? ORDER BY symbol`
)

// SaveAll inserts all quotes or none.
func SaveAll(ctx context.Context, db *sql.DB, quotes []Quote) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// After a successful Commit, this does nothing. On every other way out, it gives
	// the connection back.
	defer func() { _ = tx.Rollback() }()
	for _, q := range quotes {
		if _, err := tx.ExecContext(ctx, insertQuote, q.Symbol, q.Cents); err != nil {
			return fmt.Errorf("insert %s: %w", q.Symbol, err)
		}
	}
	return tx.Commit()
}

// Above returns the quotes with at least the given price.
func Above(ctx context.Context, db *sql.DB, cents int64) ([]Quote, error) {
	rows, err := db.QueryContext(ctx, selectAbove, cents)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }() // also if Scan fails
	var quotes []Quote
	for rows.Next() {
		var q Quote
		if err := rows.Scan(&q.Symbol, &q.Cents); err != nil {
			return nil, err
		}
		quotes = append(quotes, q)
	}
	// Next returns false at the end, and also when the connection breaks.
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return quotes, nil
}

// ErrTooLarge says that a file is larger than allowed.
var ErrTooLarge = errors.New("drill: file too large")

// ReadUpload returns the content of the file with that name below root.
func ReadUpload(root *os.Root, name string, limit int64) ([]byte, error) {
	// Look before opening: to open a named pipe blocks until somebody writes to it.
	if info, err := root.Stat(name); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("drill: %s is not a regular file", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	// The size from Stat would be out of date by now. What counts is what is read.
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return data, nil
}
