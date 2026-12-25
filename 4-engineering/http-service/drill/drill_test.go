package drill

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang-interview/4-engineering/http-service/drill/fakedb"
)

func TestApplyPatch(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       Profile
	}{
		{"nothing", `{}`, Profile{"Ann", "ann@x", new(int64(30))}},
		{"one field", `{"name":"Bob"}`, Profile{"Bob", "ann@x", new(int64(30))}},
		{"null clears", `{"email":null,"age":null}`, Profile{"Ann", "", nil}},
		{"zero is a value", `{"name":"","age":0}`, Profile{"", "ann@x", new(int64(0))}},
		{"large number", `{"age":9007199254740993}`, Profile{"Ann", "ann@x", new(int64(9007199254740993))}},
	} {
		got, err := ApplyPatch(Profile{"Ann", "ann@x", new(int64(30))}, []byte(tt.body))
		if err != nil || !same(got, tt.want) {
			t.Errorf("%s: %+v, %v; want %+v", tt.name, got, err, tt.want)
		}
	}
}

func same(a, b Profile) bool {
	if (a.Age == nil) != (b.Age == nil) || a.Age != nil && *a.Age != *b.Age {
		return false
	}
	return a.Name == b.Name && a.Email == b.Email
}

func TestApplyPatchRejectsAndChangesNothing(t *testing.T) {
	age := int64(30)
	before := Profile{"Ann", "ann@x", &age}
	for _, body := range []string{`{"name":"Bob","agee":1}`, `{"name":"Bob","age":"x"}`, `{"name":"Bob","age":1.5}`, `{"name":"Bob"`, `{"name":"Bob"}{}`, ``} {
		if got, err := ApplyPatch(before, []byte(body)); err == nil || !same(got, before) {
			t.Errorf("%s: %+v, %v; want an error and no change", body, got, err)
		}
	}
	if _, err := ApplyPatch(before, []byte(`{"age":31}`)); err != nil || age != 30 {
		t.Errorf("the caller's age is now %d (%v); want 30", age, err)
	}
}

func ok(s string) func() (string, error) { return func() (string, error) { return s, nil } }

func TestWriteStatus(t *testing.T) {
	var out strings.Builder
	err := WriteStatus(&out, []Row{
		{"Service A", "https://example.com/a?x=1&y=2", ok("ok")},
		{`<script>alert(1)</script>`, `javascript:alert(1)`, ok(`<img onerror="x">`)},
	})
	got := out.String()
	want := "<ul>\n<li><a href=\"https://example.com/a?x=1&amp;y=2\">Service A</a> ok</li>\n"
	if err != nil || !strings.HasPrefix(got, want) || !strings.HasSuffix(got, "</li>\n</ul>\n") {
		t.Errorf("WriteStatus wrote\n%s(%v); want it to begin with\n%s", got, err, want)
	}
	for _, bad := range []string{"<script>", "javascript:", "<img", `onerror="`} {
		if strings.Contains(got, bad) {
			t.Errorf("the page contains %q:\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "&lt;script&gt;alert(1)") {
		t.Errorf("the name does not appear as text:\n%s", got)
	}
}

func TestWriteStatusWritesAllOrNothing(t *testing.T) {
	broken := errors.New("no answer")
	var out strings.Builder
	err := WriteStatus(&out, []Row{
		{"A", "/a", ok("ok")},
		{"B", "/b", func() (string, error) { return "", broken }},
	})
	if !errors.Is(err, broken) || out.Len() != 0 {
		t.Errorf("error = %v after %d bytes; want %v and nothing written", err, out.Len(), broken)
	}
}

func open(t *testing.T) (*sql.DB, *fakedb.DB, context.Context) {
	t.Helper()
	db, state := fakedb.Open()
	t.Cleanup(func() { _ = db.Close() })
	// A connection that is not given back shows as this timeout in the next call.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return db, state, ctx
}

var list = []Quote{{"A", 5}, {"B", 10}, {"C", 15}}

func TestSaveAllAndAbove(t *testing.T) {
	db, _, ctx := open(t)
	if err := SaveAll(ctx, db, list); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		got, err := Above(ctx, db, 10)
		if err != nil || !slices.Equal(got, list[1:]) {
			t.Fatalf("Above(10) = %v, %v; want %v", got, err, list[1:])
		}
	}
	if err := SaveAll(ctx, db, nil); err != nil {
		t.Errorf("SaveAll of nothing: %v", err)
	}
}

func TestSaveAllOrNone(t *testing.T) {
	db, state, ctx := open(t)
	state.FailInsert = "C"
	for range 2 {
		if err := SaveAll(ctx, db, list); !errors.Is(err, fakedb.ErrBroken) {
			t.Fatalf("error = %v; want %v", err, fakedb.ErrBroken)
		}
	}
	if n := state.Len(); n != 0 {
		t.Errorf("%d rows were saved although one failed; want 0", n)
	}
	state.FailInsert, state.FailCommit = "", true
	if err := SaveAll(ctx, db, list); !errors.Is(err, fakedb.ErrBroken) {
		t.Errorf("a failed commit returned %v; want %v", err, fakedb.ErrBroken)
	}
	state.FailCommit = false
	if err := SaveAll(ctx, db, list); err != nil || state.Len() != 3 {
		t.Errorf("after the failures: %v, %d rows; want nil and 3", err, state.Len())
	}
}

func TestAboveReportsABrokenConnection(t *testing.T) {
	db, state, ctx := open(t)
	if err := SaveAll(ctx, db, list); err != nil {
		t.Fatal(err)
	}
	state.FailAfter = 2
	for range 2 {
		if got, err := Above(ctx, db, 0); !errors.Is(err, fakedb.ErrBroken) {
			t.Fatalf("Above = %v, %v; want %v and not a short list", got, err, fakedb.ErrBroken)
		}
	}
}

func TestReadUpload(t *testing.T) {
	dir := t.TempDir()
	uploads := filepath.Join(dir, "uploads")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(uploads, "sub"), 0o755))
	must(os.Mkdir(filepath.Join(dir, "uploads-private"), 0o755)) // begins with the same text
	for name, data := range map[string]string{
		"secret": "secret", "uploads-private/x": "secret", "uploads/a.txt": "hello", "uploads/sub/b": "", "uploads/exact": "1234567890", "uploads/more": "12345678901",
	} {
		must(os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644))
	}
	must(os.Symlink("../secret", filepath.Join(uploads, "link")))
	must(os.Symlink("..", filepath.Join(uploads, "up")))
	must(os.Symlink("a.txt", filepath.Join(uploads, "inside")))
	must(syscall.Mkfifo(filepath.Join(uploads, "pipe"), 0o644))
	root, err := os.OpenRoot(uploads)
	must(err)
	defer func() { _ = root.Close() }()

	for name, want := range map[string]string{"a.txt": "hello", "sub/b": "", "exact": "1234567890", "inside": "hello", "sub/../a.txt": "hello"} {
		if got, err := ReadUpload(root, name, 10); err != nil || string(got) != want {
			t.Errorf("ReadUpload(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
	for _, name := range []string{
		"../secret", "sub/../../secret", filepath.Join(dir, "secret"), "../uploads-private/x", "link", "up/secret", "sub", ".", "", "missing", "pipe",
	} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			if got, err := ReadUpload(root, name, 10); err == nil {
				t.Errorf("ReadUpload(%q) = %q; want an error", name, got)
			}
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("ReadUpload(%q) blocks", name)
		}
	}
	if got, err := ReadUpload(root, "more", 10); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a file of 11 bytes with the limit 10: %q, %v; want ErrTooLarge", got, err)
	}
}
