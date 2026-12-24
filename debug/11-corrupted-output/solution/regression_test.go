package records

import (
	"strings"
	"testing"
)

// The input is larger than the buffer of the scanner, so the buffer is used again.
func TestEarlyRecordsSurviveLaterLines(t *testing.T) {
	in := "first: 1\n" + strings.Repeat("other: 2\n", 10_000)
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if name, value := string(got[0].Name), string(got[0].Value); name != "first" || value != "1" {
		t.Errorf("the first record is now %q: %q; want first: 1", name, value)
	}
}
