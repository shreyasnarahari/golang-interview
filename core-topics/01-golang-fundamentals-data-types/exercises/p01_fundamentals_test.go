package exercises

import (
	"slices"
	"testing"
)

func TestCountRunes(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"Go", 2},
		{"Go 🐹", 4},
		{"été", 3},
		{"a\xffb", 3},     // one invalid byte
		{"\xe2\x82", 2},   // the start of "€", cut short
		{"e\u0301", 2},    // é as a letter and a combining accent
		{"\x00\u2028", 2}, // unusual, but valid
	} {
		if got := CountRunes(tt.in); got != tt.want {
			t.Errorf("CountRunes(%+q) = %d; want %d", tt.in, got, tt.want)
		}
	}
}

func TestBuildStringConcatenation(t *testing.T) {
	for _, tt := range []struct {
		parts []string
		want  string
	}{
		{nil, ""},
		{[]string{""}, ""},
		{[]string{"Go"}, "Go"},
		{[]string{"Hello", ", ", "", "Go", "!"}, "Hello, Go!"},
		{[]string{"\xe2", "\x82\xac", "\xff"}, "€\xff"}, // bytes are not touched
	} {
		if got := BuildStringConcatenation(tt.parts); got != tt.want {
			t.Errorf("BuildStringConcatenation(%q) = %q; want %q", tt.parts, got, tt.want)
		}
	}
}

func TestBuildStringConcatenationAllocations(t *testing.T) {
	parts := slices.Repeat([]string{"12345"}, 1000)
	allocs := testing.AllocsPerRun(100, func() { BuildStringConcatenation(parts) })
	if allocs > 15 {
		t.Errorf("joining 1000 parts made %v allocations; want at most 15", allocs)
	}
}
