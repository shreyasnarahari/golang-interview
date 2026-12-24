// Package search finds documents by the words in their titles.
//
//   - Search returns at most k documents whose title contains every word of the query,
//     as a part of the title and ignoring case. An empty query finds nothing.
//   - The best ones come first: those in which the words occur more often in total. If
//     two are equal, the one with the lower ID comes first.
//   - An Index may be searched by several goroutines, while nobody adds to it.
package search

import (
	"cmp"
	"slices"
	"strings"
)

// Doc is a document.
type Doc struct {
	ID    int
	Title string
}

// Index holds documents.
type Index struct {
	entries []entry
}

type entry struct {
	doc   Doc
	lower string // the title in lower case
}

// Add adds a document. Its ID is not in the index yet.
func (x *Index) Add(d Doc) {
	x.entries = append(x.entries, entry{d, strings.ToLower(d.Title)})
}

// Search returns the best k documents for a query.
func (x *Index) Search(query string, k int) []Doc {
	type hit struct {
		doc   Doc
		score int
	}
	var hits []hit
	for _, e := range x.entries {
		if s := score(e.lower, query); s > 0 {
			hits = append(hits, hit{e.doc, s})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.doc.ID, b.doc.ID))
	})
	var best []Doc
	for _, h := range hits[:min(k, len(hits))] {
		best = append(best, h.doc)
	}
	return best
}

// score returns how often the words of the query occur in the title, or 0 if one of
// them does not. The title is in lower case.
func score(title, query string) int {
	total := 0
	for _, word := range strings.Fields(strings.ToLower(query)) {
		n := strings.Count(title, word)
		if n == 0 {
			return 0
		}
		total += n
	}
	return total
}
