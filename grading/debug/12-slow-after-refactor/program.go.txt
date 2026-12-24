// Package report writes events as lines of text, with one tab between two columns.
package report

import (
	"bufio"
	"fmt"
	"io"
	"time"
)

// Event is something that happened.
type Event struct {
	Time    time.Time
	Source  string
	Message string
	Labels  map[string]string
}

// Write writes one line for each event. The labels are in alphabetical order.
func Write(w io.Writer, events []Event) error {
	out := bufio.NewWriter(w)
	for _, e := range events {
		fmt.Fprintf(out, "%s\t%s\t%s", e.Time.UTC().Format(time.RFC3339), escape(e.Source), escape(e.Message))
		for _, name := range sorted(e.Labels) {
			fmt.Fprintf(out, "\t%s=%s", escape(name), escape(e.Labels[name]))
		}
		if err := out.WriteByte('\n'); err != nil {
			return err
		}
	}
	return out.Flush()
}
