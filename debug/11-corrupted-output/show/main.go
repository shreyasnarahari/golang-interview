// Command show parses a small file and a larger one.
package main

import (
	"fmt"
	"strings"

	records "golang-interview/debug/11-corrupted-output"
)

func main() {
	for _, n := range []int{10, 100, 500, 1000} {
		var in strings.Builder
		for i := range n {
			fmt.Fprintf(&in, "host-%04d: 10.0.%d.%d\n", i, i/256, i%256)
		}
		got, err := records.Parse(strings.NewReader(in.String()))
		if err != nil {
			fmt.Println(err)
			return
		}
		wrong, example := 0, ""
		for i, r := range got {
			if want := fmt.Sprintf("host-%04d", i); string(r.Name) != want {
				wrong++
				example = fmt.Sprintf(", for example record %d is %q", i, r.Name)
			}
		}
		fmt.Printf("%4d records, %d of them wrong%s\n", len(got), wrong, example)
	}
}
