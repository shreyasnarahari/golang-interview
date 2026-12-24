package logline

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
)

var when = time.Date(2026, 12, 24, 11, 0, 0, 7_900_000, time.FixedZone("CET", 3600))

func Test1Format(t *testing.T) {
	got := string(Append(nil, when, "info", "hello", Int("user", 42), String("path", "/a"), Int("n", -1)))
	if want := "2026-12-24T10:00:00.007Z level=info msg=hello user=42 path=/a n=-1\n"; got != want {
		t.Errorf("Append =\n%q; want\n%q", got, want)
	}
}

func Test2Quoting(t *testing.T) {
	for s, want := range map[string]string{
		"plain":      `plain`,
		"~!#'\\":     `~!#'\`,
		"":           `""`,
		"two words":  `"two words"`,
		`say "hi"`:   `"say \"hi\""`,
		"a=b":        `"a=b"`,
		"tab\there":  `"tab\there"`,
		"\x7f":       `"\x7f"`,
		"é":          `"é"`,
		"a\nlevel=x": `"a\nlevel=x"`,
	} {
		line := string(Append(nil, when, "info", s, String("k", s)))
		if !strings.HasSuffix(line, " msg="+want+" k="+want+"\n") {
			t.Errorf("Append of %q = %q; want %s", s, line, want)
		}
	}
}

func Test3NoAllocation(t *testing.T) {
	buf := make([]byte, 0, 1024)
	msg := "request \"served\" to a client whose name is not short" // needs quoting
	for name, f := range map[string]func(){
		"plain":  func() { buf = Append(buf[:0], when, "info", "served", Int("status", 200), String("path", "/index")) },
		"quoted": func() { buf = Append(buf[:0], when, "info", msg, String("agent", msg), Int("bytes", 1<<40)) },
	} {
		if n := testing.AllocsPerRun(200, f); n != 0 {
			t.Errorf("%s: %v allocations; want 0", name, n)
		}
	}
}

func Test4KeepsThePrefix(t *testing.T) {
	backing := []byte("first\n-----")
	got := Append(backing[:6:6], when, "info", "x")
	if !bytes.HasPrefix(got, []byte("first\n2026-")) || string(backing) != "first\n-----" {
		t.Errorf("Append = %q, and the array behind dst is now %q", got, backing)
	}
}

// Whatever the strings are, the line can be taken apart again.
func FuzzAppend(f *testing.F) {
	f.Add("hello", "world")
	f.Add("a b", "=")
	f.Add("\n", "\"")
	f.Add("\xff", "\u2028")
	f.Add("", "\\")
	f.Fuzz(func(t *testing.T, msg, value string) {
		line := string(Append(nil, when, "info", msg, String("k", value)))
		if strings.Count(line, "\n") != 1 || !strings.HasSuffix(line, "\n") {
			t.Fatalf("%q does not have exactly one newline, at its end", line)
		}
		rest := strings.TrimSuffix(line[strings.Index(line, "msg="):], "\n")
		for _, want := range []struct{ key, text string }{{"msg", msg}, {"k", value}} {
			rest = strings.TrimPrefix(rest, want.key+"=")
			token, err := strconv.QuotedPrefix(rest)
			got := ""
			if err == nil {
				got, err = strconv.Unquote(token)
			} else {
				token, _, _ = strings.Cut(rest, " ")
				got, err = token, nil
			}
			if err != nil || got != want.text {
				t.Fatalf("%s in %q reads as %q, %v; want %q", want.key, line, got, err, want.text)
			}
			rest = strings.TrimPrefix(rest[len(token):], " ")
		}
	})
}
