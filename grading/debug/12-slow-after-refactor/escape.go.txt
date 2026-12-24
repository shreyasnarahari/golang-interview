package report

import "strings"

// escape protects the characters that have a meaning in the report.
func escape(s string) string {
	r := strings.NewReplacer("\\", `\\`, "\t", `\t`, "\n", `\n`)
	return r.Replace(s)
}
