package drill_test

import (
	"slices"
	"testing"

	drill "golang-interview/4-engineering/testing/drill"
)

func FuzzRoundTrip(f *testing.F) {
	f.Add("a", "b")
	f.Add("", "")       // empty elements must survive
	f.Add("1:x", "2")   // looks like the format itself
	f.Add("é", "日本")    // more bytes than characters
	f.Add("\xff", "\n") // not valid UTF-8
	f.Fuzz(func(t *testing.T, a, b string) {
		in := []string{a, b}
		out, err := drill.Decode(drill.Encode(in))
		if err != nil || !slices.Equal(in, out) {
			t.Errorf("Decode(Encode(%q)) = %q, %v", in, out, err)
		}
	})
}

// The other direction: whatever Decode accepts, Encode must reproduce.
func FuzzDecode(f *testing.F) {
	for _, s := range []string{"", ":", "1:a", "1:", "-1:a", "+1:a", "01:a", "9999999999999999999:a", "x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		items, err := drill.Decode(s)
		if err != nil {
			return
		}
		if got := drill.Encode(items); got != s {
			t.Errorf("Decode(%q) = %q, which encodes as %q", s, items, got)
		}
	})
}
