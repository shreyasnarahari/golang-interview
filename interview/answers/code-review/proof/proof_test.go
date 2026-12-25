package proof

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	sessions "golang-interview/interview/code-review/01-sessions"
	importer "golang-interview/interview/code-review/02-import"
	thumbs "golang-interview/interview/code-review/03-thumbnails"
	offers "golang-interview/interview/code-review/04-offers"
	settings "golang-interview/interview/code-review/05-settings"
	transfer "golang-interview/interview/code-review/06-transfer"
	documents "golang-interview/interview/code-review/07-documents"
	parallel "golang-interview/interview/code-review/08-parallel"
	webhooks "golang-interview/interview/code-review/09-webhooks"
	nightly "golang-interview/interview/code-review/10-nightly"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// 01

type users struct{}

func (users) Password(string) (string, error) { return "secret", nil }
func (users) Roles(string) []string           { return []string{"reader"} }

func TestTwoLoginsInOneSecondShareAToken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the second does not end
		s := sessions.New(users{})
		ann, err := s.Login("ann", "secret")
		must(t, err)
		bob, err := s.Login("bob", "secret")
		must(t, err)
		if session, _ := s.Get(ann); ann != bob || session.User != "bob" {
			t.Errorf("Ann's token belongs to %s", session.User)
		}
		session, _ := s.Get(bob)
		session.Roles[0] = "admin"
		if again, _ := s.Get(bob); again.Roles[0] != "admin" {
			t.Error("the store gives away a copy")
		}
	})
}

// 02

// database notes what an import does.
type database struct {
	queries            []string
	commits, rollbacks int
}

func (d *database) Connect(context.Context) (driver.Conn, error) { return d, nil }
func (d *database) Driver() driver.Driver                        { return nil }
func (d *database) Prepare(string) (driver.Stmt, error)          { return nil, errors.New("not supported") }
func (d *database) Close() error                                 { return nil }
func (d *database) Begin() (driver.Tx, error)                    { return d, nil }
func (d *database) Commit() error                                { d.commits++; return nil }
func (d *database) Rollback() error                              { d.rollbacks++; return nil }
func (d *database) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	d.queries = append(d.queries, query)
	return driver.RowsAffected(1), nil
}

func TestImportOfABrokenFile(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)
	file := filepath.Join(t.TempDir(), "prices.csv")
	must(t, os.WriteFile(file, []byte("a,19.99\nb,oops\nx'); DROP TABLE prices; --,1\nbroken\nc,1\n"), 0o644))
	d := new(database)
	n, err := importer.Import(t.Context(), sql.OpenDB(d), []string{file})
	if err != nil || n != 0 || d.commits != 1 || len(d.queries) != 3 {
		t.Fatalf("Import = %d, %v, with %d commits of %d inserts; want 0, nil, 1 and 3", n, err, d.commits, len(d.queries))
	}
	for i, part := range []string{"1998)", "0)", "DROP TABLE"} {
		if !strings.Contains(d.queries[i], part) {
			t.Errorf("query %d is %s; want it to contain %s", i+1, d.queries[i], part)
		}
	}
}

func TestImportLeaksItsTransaction(t *testing.T) {
	d := new(database)
	db := sql.OpenDB(d)
	if _, err := importer.Import(t.Context(), db, []string{"/does/not/exist"}); err == nil {
		t.Fatal("no error")
	}
	if d.rollbacks != 0 || db.Stats().InUse != 1 {
		t.Errorf("%d rollbacks, %d connections in use", d.rollbacks, db.Stats().InUse)
	}
}

// 03

func TestThumbnailOfSomethingElsePanics(t *testing.T) {
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "internal") }))
	defer inside.Close()
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	// That it asks a server on localhost at all is the other defect.
	thumbs.Handler(httptest.NewRecorder(), httptest.NewRequest("GET", "/thumb?url="+inside.URL, nil))
}

// 04

type shop struct {
	name  string
	cents int
	err   error
}

func (s shop) Name() string                               { return s.name }
func (s shop) Price(context.Context, string) (int, error) { return s.cents, s.err }

func TestOneShopWithAnErrorSpoilsTheResult(t *testing.T) {
	got, err := offers.Find(t.Context(), []offers.Shop{shop{"a", 100, nil}}, "x")
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %v, %v", got, err)
	}
	if _, err := offers.Find(t.Context(), []offers.Shop{shop{"b", 0, errors.New("closed")}}, "x"); err == nil {
		t.Error("the error is not returned")
	}
}

// 05

func TestRemovedFeaturesStayOn(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	must(t, os.WriteFile(file, []byte(`{"Features": {"beta": true}, "Limits": {"blocked": 0}}`), 0o644))
	must(t, settings.Load(file))
	must(t, os.WriteFile(file, []byte(`{"Features": {}}`), 0o644))
	must(t, settings.Load(file))
	if !settings.Enabled("beta") || settings.Limit("blocked") != 100 {
		t.Errorf("beta is %t, and the limit is %d", settings.Enabled("beta"), settings.Limit("blocked"))
	}
}

// 06

func TestNegativeTransferTakesMoney(t *testing.T) {
	mine, yours := transfer.Open("mine", 0), transfer.Open("yours", 100)
	must(t, transfer.Transfer(mine, yours, -100))
	if mine.Balance() != 100 {
		t.Errorf("I have %v", mine.Balance())
	}
}

func TestOppositeTransfersBlock(t *testing.T) {
	for range 1000 {
		a, b := transfer.Open("a", 1e9), transfer.Open("b", 1e9)
		done := make(chan struct{}, 2)
		for _, pair := range [][2]*transfer.Account{{a, b}, {b, a}} {
			go func() {
				for range 5000 {
					_ = transfer.Transfer(pair[0], pair[1], 1)
				}
				done <- struct{}{}
			}()
		}
		for range 2 {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				return // both wait for each other
			}
		}
	}
	t.Error("they never blocked")
}

// 07

func TestUploadIntoTheDirectoryOfSomebodyElse(t *testing.T) {
	root := t.TempDir()
	must(t, os.Mkdir(filepath.Join(root, "bob"), 0o755))
	must(t, os.WriteFile(filepath.Join(root, "bob", "cv"), []byte("Bob"), 0o644))
	s := &documents.Server{Root: root, User: func(*http.Request) string { return "eve" }}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /documents/{name...}", s.Upload)
	mux.HandleFunc("GET /documents/{name...}", s.Download)
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("PUT", "/documents/..%2Fbob%2Fcv", strings.NewReader("<script>")))
	if data, _ := os.ReadFile(filepath.Join(root, "bob", "cv")); string(data) != "<script>" {
		t.Errorf("Bob's file has %q", data)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/documents/..%2Fbob%2Fcv", nil))
	if got := w.Result().Header.Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Errorf("the browser gets it as %q", got)
	}
}

type broken struct{ io.Reader }

func (b broken) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func TestHalfAnUploadIsStored(t *testing.T) {
	s := &documents.Server{Root: t.TempDir(), User: func(*http.Request) string { return "ann" }}
	r := httptest.NewRequest("PUT", "/", broken{strings.NewReader("half")})
	r.SetPathValue("name", "x")
	w := httptest.NewRecorder()
	s.Upload(w, r)
	if data, _ := os.ReadFile(filepath.Join(s.Root, "ann", "x")); w.Code != 200 || string(data) != "half" {
		t.Errorf("status %d, and the file has %q", w.Code, data)
	}
}

// 08

func TestResultsInTheWrongOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := parallel.Map(t.Context(), []int{3, 1, 2}, func(_ context.Context, n int) (int, error) {
			time.Sleep(time.Duration(n) * time.Second)
			return n, nil
		})
		if err != nil || !slices.Equal(got, []int{1, 2, 3}) {
			t.Errorf("Map = %v, %v", got, err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	got, err := parallel.Map(ctx, []int{0, 1}, func(_ context.Context, n int) (int, error) {
		time.Sleep(time.Duration(n) * 100 * time.Millisecond)
		return n, nil
	})
	if err != nil || len(got) != 1 {
		t.Errorf("after the end of the context: %v, %v; want one of two, and no error", got, err)
	}
}

// 09

func TestRepetitionsAreEmpty(t *testing.T) {
	var text bytes.Buffer
	log.SetOutput(&text)
	defer log.SetOutput(os.Stderr)
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if bodies = append(bodies, string(b)); len(bodies) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()
	s := &webhooks.Sender{Client: server.Client(), Secret: []byte("key")}
	err := s.Send(server.URL, []byte("message"))
	if len(bodies) > 1 && bodies[1] == "message" || err == nil && len(bodies) < 2 {
		t.Errorf("the receiver got %q, %v", bodies, err)
	}
	if !strings.Contains(text.String(), "6b6579") { // key
		t.Errorf("the secret is not in the log: %s", text.String())
	}
}

// 10

func TestEverySecondDay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runs := 0
		over := false
		s := nightly.New("Europe/Berlin")
		s.Add(&nightly.Job{Name: "report", Hour: 3, Run: func() error {
			if over {
				runtime.Goexit() // there is no other way to end the scheduler
			}
			runs++
			time.Sleep(time.Minute)
			return nil
		}})
		s.Start()
		time.Sleep(10 * 24 * time.Hour)
		synctest.Wait()
		if runs != 5 {
			t.Errorf("%d runs in 10 days", runs)
		}
		over = true
		time.Sleep(3 * 24 * time.Hour)
	})
}
