package report

import "strings"

// replacer is built once. It is safe for concurrent use.
var replacer = strings.NewReplacer("\\", `\\`, "\t", `\t`, "\n", `\n`)

// escape protects the characters that have a meaning in the report.
func escape(s string) string {
	return replacer.Replace(s)
}
