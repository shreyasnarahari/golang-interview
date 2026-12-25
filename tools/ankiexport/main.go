// Command ankiexport converts the recall questions into a deck that Anki can import
// (anki.tsv).
//
// The questions are in interview/recall/<NN>-<topic>.md, and the answers in
// interview/answers/recall, in a file with the same name. Both have the same numbers:
//
//	### 05.02 What is the difference between a buffered and an unbuffered channel?
//
//	Level 1
//
//	<optional code that the question is about>
//
// and
//
//	### 05.02
//
//	<the answer, until the next heading>
//
// The columns are front, back and tags. The tags hold the topic and the level, so that the
// deck can be filtered in Anki, for example with "tag:channels tag:level3".
package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type card struct {
	id          string // such as 05.02
	front, back string // Markdown
	tags        []string
}

func main() {
	out := flag.String("out", "anki.tsv", "output `file`")
	flag.Parse()
	cards, err := readCards("interview")
	if err == nil {
		err = os.WriteFile(*out, []byte(encode(cards)), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ankiexport:", err)
		os.Exit(1)
	}
	fmt.Printf("ankiexport: wrote %d cards to %s\n", len(cards), *out)
}

// readCards reads all questions below dir, with their answers.
func readCards(dir string) ([]card, error) {
	files, err := filepath.Glob(filepath.Join(dir, "recall", "[0-9][0-9]-*.md"))
	if err != nil {
		return nil, err
	}
	var cards []card
	for _, file := range files {
		questions, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		answers, err := os.ReadFile(filepath.Join(dir, "answers", "recall", filepath.Base(file)))
		if err != nil {
			return nil, err
		}
		_, topic, _ := strings.Cut(strings.TrimSuffix(filepath.Base(file), ".md"), "-")
		found, err := parse(topic, string(questions), string(answers))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		cards = append(cards, found...)
	}
	if len(cards) == 0 {
		return nil, errors.New("no questions found; has the format changed?")
	}
	return cards, nil
}

var (
	heading = regexp.MustCompile(`(?m)^### (\d\d\.\d\d)(?: (.+))?$`)
	level   = regexp.MustCompile(`^Level ([123])(?:\n|$)`)
)

// section is a heading with a number, and what follows it.
type section struct{ id, title, body string }

func sections(doc string) []section {
	var found []section
	marks := heading.FindAllStringSubmatchIndex(doc, -1)
	for i, m := range marks {
		end := len(doc)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		s := section{id: doc[m[2]:m[3]], body: strings.TrimSpace(doc[m[1]:end])}
		if m[4] >= 0 {
			s.title = doc[m[4]:m[5]]
		}
		found = append(found, s)
	}
	return found
}

// parse joins questions and answers. Each question needs exactly one answer.
func parse(topic, questions, answers string) ([]card, error) {
	backs := make(map[string]string)
	for _, s := range sections(answers) {
		if _, ok := backs[s.id]; ok || s.body == "" {
			return nil, fmt.Errorf("the answer %s is empty or there twice", s.id)
		}
		backs[s.id] = s.body
	}
	var cards []card
	for _, s := range sections(questions) {
		m := level.FindStringSubmatch(s.body)
		back, ok := backs[s.id]
		switch {
		case s.title == "":
			return nil, fmt.Errorf("%s has no question", s.id)
		case m == nil:
			return nil, fmt.Errorf("%s has no level", s.id)
		case !ok:
			return nil, fmt.Errorf("there is no answer to %s, or the question is there twice", s.id)
		}
		delete(backs, s.id)
		front := strings.TrimSpace(s.title + "\n" + strings.TrimSpace(s.body[len(m[0]):]))
		cards = append(cards, card{id: s.id, front: front, back: back, tags: []string{topic, "level" + m[1]}})
	}
	for id := range backs {
		return nil, fmt.Errorf("there is an answer %s without a question", id)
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
