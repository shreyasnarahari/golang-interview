package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	questions = "# Channels\n\n### 05.01 What does this do?\n\nLevel 1\n\n```go\ncase v := <-work:\n\tfmt.Println(v)\n```\n\n### 05.02 What is `**T`?\n\nLevel 3\n"
	answers   = "# Channels: answers\n\n### 05.01\n\nIt `blocks`.\n\n### 05.02\n\nA pointer to a `*T`:\n```go\nvar p **T\n```\n"
)

func TestParse(t *testing.T) {
	cards, err := parse("channels", questions, answers)
	if err != nil || len(cards) != 2 {
		t.Fatalf("parse = %d cards, %v; want 2", len(cards), err)
	}
	if c := cards[0]; !strings.HasPrefix(c.front, "What does this do?") || !strings.Contains(c.front, "<-work") || strings.Contains(c.front, "Level") || c.back != "It `blocks`." {
		t.Errorf("the first card is wrong:\nfront: %s\nback: %s", c.front, c.back)
	}
	if c := cards[1]; c.front != "What is `**T`?" || !strings.Contains(c.back, "var p") {
		t.Errorf("the second card is wrong:\nfront: %s\nback: %s", c.front, c.back)
	}
	for i, want := range []string{"level1", "level3"} {
		if !slices.Equal(cards[i].tags, []string{"channels", want}) {
			t.Errorf("card %d has the tags %q; want channels and %s", i, cards[i].tags, want)
		}
	}
}

func TestQuestionsAndAnswersHaveToFit(t *testing.T) {
	for name, tt := range map[string]struct{ questions, answers string }{
		"no answer":     {"### 01.01 Why?\n\nLevel 1\n", ""},
		"empty answer":  {"### 01.01 Why?\n\nLevel 1\n", "### 01.01\n"},
		"no question":   {"### 01.01 Why?\n\nLevel 1\n", "### 01.01\n\nx\n### 01.02\n\ny\n"},
		"no level":      {"### 01.01 Why?\n", "### 01.01\n\nx\n"},
		"a level of 12": {"### 01.01 Why?\n\nLevel 12\n", "### 01.01\n\nx\n"},
		"twice":         {"### 01.01 Why?\n\nLevel 1\n### 01.01 Why?\n\nLevel 1\n", "### 01.01\n\nx\n"},
		"no text":       {"### 01.01\n\nLevel 1\n", "### 01.01\n\nx\n"},
	} {
		if _, err := parse("x", tt.questions, tt.answers); err == nil {
			t.Errorf("%s: parse accepts it", name)
		}
	}
}

func TestHTML(t *testing.T) {
	for _, tt := range []struct{ md, want string }{
		{"a < b && c", "a &lt; b &amp;&amp; c"},
		{"use `<-ch` **now**", "use <code>&lt;-ch</code> <b>now</b>"},
		{"what is `**T` or `**U`?", "what is <code>&#42;&#42;T</code> or <code>&#42;&#42;U</code>?"},
		{"**`x` is bold**", "<b><code>x</code> is bold</b>"},
		{"one\ntwo", "one<br>two"},
		{"see:\n```go\nif a < b {\n\tf()\n}\n```\ndone", "see:<pre><code>if a &lt; b {<br>    f()<br>}</code></pre>done"},
	} {
		if got := toHTML(tt.md); got != tt.want {
			t.Errorf("toHTML(%q)\n got %s\nwant %s", tt.md, got, tt.want)
		}
	}
}

// The real questions must export cleanly: one line per card, three columns.
func TestExportOfTheRealQuestions(t *testing.T) {
	cards, err := readCards("../../interview")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) < 100 {
		t.Errorf("only %d cards", len(cards))
	}
	for line := range strings.Lines(encode(cards)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		if n := strings.Count(line, "\t"); n != 2 {
			t.Errorf("%d tabs in the line %.80q; want 2", n, line)
		}
		if strings.Contains(line, "```") {
			t.Errorf("a code fence was not converted in %.80q", line)
		}
	}
}
