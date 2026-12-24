// Command ankiexport converts the question banks into a deck that Anki can
// import (anki.tsv).
//
// It reads core-topics/<NN-*>/question-bank/*.md, where a card looks like this:
//
//	### Q: <question, one line>
//	<optional code that the question is about>
//	**Frequency**: often | sometimes | rare-senior
//	**Why interviewers ask**: ...
//	**Answer**: ...
//	**Follow-ups**: ...
//
// Everything before the Frequency line is the front of the card.
//
// The columns are front, back and tags. The tags hold the module, the difficulty
// (easy, medium, hard or real) and the frequency, so that the deck can be
// filtered in Anki, for example with "tag:m07 tag:often".
package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type card struct {
	front, back string // Markdown
	tags        []string
}

func main() {
	out := flag.String("out", "anki.tsv", "output `file`")
	flag.Parse()
	cards, err := readCards("core-topics")
	if err == nil {
		err = os.WriteFile(*out, []byte(encode(cards)), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ankiexport:", err)
		os.Exit(1)
	}
	fmt.Printf("ankiexport: wrote %d cards to %s\n", len(cards), *out)
}

// readCards parses every question bank below root.
func readCards(root string) ([]card, error) {
	var cards []card
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" || filepath.Base(filepath.Dir(path)) != "question-bank" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		found, err := parse(string(data))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		module, difficulty := classify(path)
		for i := range found {
			found[i].tags = append([]string{module, difficulty}, found[i].tags...)
		}
		cards = append(cards, found...)
		return nil
	})
	if err == nil && len(cards) == 0 {
		err = errors.New("no cards found; has the question-bank format changed?")
	}
	return cards, err
}

// classify derives the module tag (m01 to m15) and the difficulty from a path.
func classify(path string) (module, difficulty string) {
	for part := range strings.SplitSeq(filepath.ToSlash(path), "/") {
		if len(part) > 3 && part[2] == '-' && part[0] >= '0' && part[0] <= '9' {
			module = "m" + part[:2]
		}
	}
	difficulty = strings.TrimSuffix(filepath.Base(path), ".md")
	if strings.HasPrefix(difficulty, "real-interview") {
		difficulty = "real"
	}
	return module, difficulty
}

var frequency = regexp.MustCompile(`(?m)^\*\*Frequency\*\*:\s*([a-z-]+)`)

// parse returns the cards of one question bank, tagged with their frequency.
func parse(doc string) ([]card, error) {
	var cards []card
	for i, section := range strings.Split("\n"+doc, "\n### Q:") {
		if i == 0 {
			continue // the title of the file
		}
		question, _, _ := strings.Cut(section, "\n")
		question = strings.TrimSpace(question)
		m := frequency.FindStringSubmatchIndex(section)
		if m == nil {
			return nil, fmt.Errorf("no Frequency line for %q", question)
		}
		cards = append(cards, card{
			front: strings.TrimSpace(section[:m[0]]),
			back:  strings.TrimSpace(section[m[0]:]),
			tags:  []string{section[m[2]:m[3]]},
		})
	}
	return cards, nil
}

// encode writes the cards in Anki's tab-separated format, with HTML fields.
func encode(cards []card) string {
	var b strings.Builder
	b.WriteString("#separator:tab\n#html:true\n#notetype:Basic\n#columns:front,back,tags\n#tags column:3\n")
	for _, c := range cards {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", toHTML(c.front), toHTML(c.back), strings.Join(c.tags, " "))
	}
	return b.String()
}

var (
	codeSpan = regexp.MustCompile("`([^`]+)`")
	bold     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
)

// toHTML converts the Markdown that the question banks use to HTML on a single
// line: code blocks, code spans, bold text and line breaks. All text is escaped,
// so that <-ch or map[K]V reaches the card as it was written.
func toHTML(md string) string {
	var b strings.Builder
	var code []string
	inCode, needBreak := false, false
	for line := range strings.SplitSeq(md, "\n") {
		fence := strings.HasPrefix(strings.TrimSpace(line), "```")
		switch {
		case fence && !inCode:
			inCode, code = true, nil
		case fence:
			b.WriteString("<pre><code>" + strings.Join(code, "<br>") + "</code></pre>")
			inCode, needBreak = false, false // a pre element is a block already
		case inCode:
			code = append(code, html.EscapeString(strings.ReplaceAll(line, "\t", "    ")))
		default:
			if needBreak {
				b.WriteString("<br>")
			}
			b.WriteString(inline(strings.ReplaceAll(line, "\t", "    ")))
			needBreak = true
		}
	}
	if inCode { // an unclosed block; keep its text
		b.WriteString("<pre><code>" + strings.Join(code, "<br>") + "</code></pre>")
	}
	return b.String()
}

// inline converts one line of text. Bold markers inside a code span are part of
// the code, so the two are handled separately.
func inline(line string) string {
	var b strings.Builder
	end := 0
	text := func(s string) {
		b.WriteString(html.EscapeString(s))
	}
	for _, m := range codeSpan.FindAllStringSubmatchIndex(line, -1) {
		text(line[end:m[0]])
		b.WriteString("<code>" + strings.ReplaceAll(html.EscapeString(line[m[2]:m[3]]), "*", "&#42;") + "</code>")
		end = m[1]
	}
	text(line[end:])
	return bold.ReplaceAllString(b.String(), "<b>$1</b>")
}
