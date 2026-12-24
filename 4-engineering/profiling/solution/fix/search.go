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

type hit struct {
	doc   Doc
	score int
}

// compare orders hits from the best to the worst.
func compare(a, b hit) int {
	return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.doc.ID, b.doc.ID))
}

// Search returns the best k documents for a query.
func (x *Index) Search(query string, k int) []Doc {
	// The query is the same for all documents, so it is taken apart once.
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 || k <= 0 {
		return nil
	}
	// Only the best k hits are kept, in order. Most of the others are turned away
	// after a single comparison with the last one.
	best := make([]hit, 0, min(k, len(x.entries))+1)
	for i := range x.entries {
		e := &x.entries[i]
		s := score(e.lower, words)
		if s == 0 {
			continue
		}
		h := hit{e.doc, s}
		if len(best) == k {
			if compare(best[k-1], h) < 0 {
				continue
			}
			best = best[:k-1]
		}
		at, _ := slices.BinarySearchFunc(best, h, compare)
		best = slices.Insert(best, at, h)
	}
	var docs []Doc
	for _, h := range best {
		docs = append(docs, h.doc)
	}
	return docs
}

// score returns how often the words occur in the title, or 0 if one of them does not.
func score(title string, words []string) int {
	total := 0
	for _, word := range words {
		n := strings.Count(title, word)
		if n == 0 {
			return 0
		}
		total += n
	}
	return total
}
