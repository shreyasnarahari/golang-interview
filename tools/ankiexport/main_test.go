package main

import (
	"slices"
	"strings"
	"testing"
)

const bank = "# Topic 08\n\n" +
	"### Q: What does this do?\n```go\ncase v := <-work:\n\tfmt.Println(v)\n```\n" +
	"**Frequency**: often\n**Answer**: It `blocks`.\n\n" +
	"### Q: What is `**T`?\n**Frequency**: rare-senior\n**Answer**: A pointer to a `*T`:\n```go\nvar p **T\n```\n**Follow-ups**: a < b && c?\n"

func TestCodeInTheQuestionIsOnTheFront(t *testing.T) {
	cards, err := parse(bank)
	if err != nil || len(cards) != 2 {
		t.Fatalf("parse = %d cards, %v; want 2", len(cards), err)
	}
	if c := cards[0]; !strings.Contains(c.front, "<-work") || strings.Contains(c.back, "<-work") {
		t.Errorf("the code is not on the front, or also on the back:\nfront: %s\nback: %s", c.front, c.back)
	}
	if c := cards[1]; strings.Contains(c.front, "var p") || !strings.Contains(c.back, "var p") {
		t.Errorf("the code of the answer is not on the back:\nfront: %s\nback: %s", c.front, c.back)
	}
	for i, want := range []string{"often", "rare-senior"} {
		if !slices.Equal(cards[i].tags, []string{want}) {
			t.Errorf("card %d has the tags %q; want %q", i, cards[i].tags, want)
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

func TestMissingFrequencyIsAnError(t *testing.T) {
	if _, err := parse("### Q: Why?\n**Answer**: Because.\n"); err == nil {
		t.Error("parse accepts a card without a Frequency line")
	}
}

// The real question banks must export cleanly: one line per card, three columns.
func TestExportOfTheQuestionBanks(t *testing.T) {
	cards, err := readCards("../../real-interview-q/recall")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) < 200 {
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
