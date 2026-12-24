package exercises

import (
	"strings"
	"testing"
	"unsafe"
)

func TestZeroCopyStringToBytes(t *testing.T) {
	// Built at run time, so the compiler cannot treat it as a constant.
	s := strings.Repeat("Go", 50)
	b := ZeroCopyStringToBytes(s)
	if string(b) != s {
		t.Fatalf("got %q; want %q", b, s)
	}
	if unsafe.SliceData(b) != unsafe.StringData(s) {
		t.Error("the slice does not share the string's memory, so it was copied")
	}
	if cap(b) != len(s) {
		t.Errorf("cap = %d; want %d, or append would write past the string", cap(b), len(s))
	}
	if b := ZeroCopyStringToBytes(""); len(b) != 0 {
		t.Errorf("the empty string gave %q", b)
	}
}

func TestGetStructFieldTag(t *testing.T) {
	type config struct {
		Host  string `json:"host_name"`
		Port  int    `xml:"p" json:"port_number"`
		Debug bool
	}
	for _, tt := range []struct {
		name  string
		obj   any
		field string
		want  string
	}{
		{"first field", config{}, "Host", "host_name"},
		{"second field", config{}, "Port", "port_number"},
		{"pointer", &config{}, "Port", "port_number"},
		{"nil pointer", (*config)(nil), "Host", "host_name"},
		{"no tag", config{}, "Debug", ""},
		{"no such field", config{}, "Missing", ""},
		{"another struct", struct {
			Host string `json:"h"`
		}{}, "Host", "h"},
	} {
		if got := GetStructFieldTag(tt.obj, tt.field); got != tt.want {
			t.Errorf("%s: GetStructFieldTag(%q) = %q; want %q", tt.name, tt.field, got, tt.want)
		}
	}
}
