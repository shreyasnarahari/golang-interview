// Package drill: small functions around things that every service does: read JSON, write
// HTML, use a database, and read a file that a client names.
package drill

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
)

// Profile is what a user can change.
type Profile struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   *int64 `json:"age"` // nil if the user does not tell
}

// ApplyPatch changes p as the JSON object in body says, and returns the result.
//
//   - A field that is missing stays as it is.
//   - A field that is null is cleared.
//   - Any other value replaces the old one, also "" and 0. Numbers are exact, up to the
//     limits of int64.
//   - An unknown field or a wrong type is an error, and the result is then p unchanged.
//
// The caller's Profile is never changed, including the number that Age points to.
func ApplyPatch(p Profile, body []byte) (Profile, error) {
	panic("TODO: implement ApplyPatch")
}

// Row is one line of the status page.
type Row struct {
	Name string
	Link string
	// Status is asked when the page is made. It may fail.
	Status func() (string, error)
}

// WriteStatus writes a page with this list. Each item is a link with the name, a space
// and the status:
//
//	<ul>
//	<li><a href="https://example.com/a">Service A</a> ok</li>
//	</ul>
//
// Names, links and states come from outside. Whatever they contain, they appear as text
// and cannot run anything in the browser. If the status of a row fails, WriteStatus
// returns that error and has written nothing.
func WriteStatus(w io.Writer, rows []Row) error {
	panic("TODO: implement WriteStatus")
}

// Quote is a row of the table quotes(symbol, cents).
type Quote struct {
	Symbol string
	Cents  int64
}

// These are the two statements that the database of the tests understands.
const (
	insertQuote = `INSERT INTO quotes (symbol, cents) VALUES (?, ?)`
	selectAbove = `SELECT symbol, cents FROM quotes WHERE cents >= ? ORDER BY symbol`
)

// SaveAll inserts all quotes or none. If the commit fails, that is an error too. In every
// case, the connection can be used by others afterwards.
func SaveAll(ctx context.Context, db *sql.DB, quotes []Quote) error {
	panic("TODO: implement SaveAll")
}

// Above returns the quotes with at least the given price, ordered by symbol. If the
// connection breaks in the middle, that is an error, and not a short list. In every case,
// the connection can be used by others afterwards.
func Above(ctx context.Context, db *sql.DB, cents int64) ([]Quote, error) {
	panic("TODO: implement Above")
}

// ErrTooLarge says that a file is larger than allowed.
var ErrTooLarge = errors.New("drill: file too large")

// ReadUpload returns the content of the file with that name below root. The name comes from a
// client. Whatever it is, and whatever is in the directory, the content of a file outside of
// root is never returned. That includes symbolic links that lead out of it.
//
// If the file has more than limit bytes, ReadUpload returns ErrTooLarge, and has read at most
// one byte more than that, even if the file grows meanwhile. Only regular files are read.
// Everything else is an error, and does not block.
func ReadUpload(root *os.Root, name string, limit int64) ([]byte, error) {
	panic("TODO: implement ReadUpload")
}
