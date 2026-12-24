package search

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

var words = []string{"Go", "Memory", "Model", "Race", "Channel", "Select", "Profile", "Heap", "Stack", "Trace", "Lock", "Atomic"}

func titles(n int) []Doc {
	rnd := rand.New(rand.NewPCG(1, 2))
	docs := make([]Doc, n)
	for i := range docs {
		title := ""
		for range 4 {
			title += words[rnd.IntN(len(words))] + fmt.Sprintf("-%d ", rnd.IntN(50))
		}
		docs[i] = Doc{i, title}
	}
	return docs
}

func TestSearch(t *testing.T) {
	var x Index
	for i, title := range []string{"The Go Memory Model", "go go go", "Channels in Go", "Rust", "GOOD GOals"} {
		x.Add(Doc{i + 1, title})
	}
	for _, tt := range []struct {
		query string
		k     int
		want  []int
	}{
		{"go", 10, []int{2, 5, 1, 3}},
		{"GO", 2, []int{2, 5}},
		{" memory  GO ", 10, []int{1}},
		{"python", 10, nil},
		{"", 10, nil},
		{"go", 0, nil},
	} {
		var got []int
		for _, d := range x.Search(tt.query, tt.k) {
			got = append(got, d.ID)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Search(%q, %d) = %v; want %v", tt.query, tt.k, got, tt.want)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	var x Index
	for _, d := range titles(5000) {
		x.Add(d)
	}
	b.ReportAllocs()
	for b.Loop() {
		x.Search("memory race", 10)
	}
}

func BenchmarkAdd(b *testing.B) {
	docs := titles(5000)
	b.ReportAllocs()
	for b.Loop() {
		var x Index
		for _, d := range docs {
			x.Add(d)
		}
	}
}
