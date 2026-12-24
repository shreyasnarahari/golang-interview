// Package logline is the reference solution.
package logline

import (
	"strconv"
	"time"
)

// Attr is a named value: a string or an integer. A field for each type costs a few
// bytes and saves the allocation that an interface would need.
type Attr struct {
	Key   string
	str   string
	num   int64
	isNum bool
}

// String returns a string attribute.
func String(key, value string) Attr { return Attr{Key: key, str: value} }

// Int returns an integer attribute.
func Int(key string, value int64) Attr { return Attr{Key: key, num: value, isNum: true} }

// Append adds one line to dst. Everything in it is an append to a slice that the
// caller owns, so nothing here can escape.
func Append(dst []byte, t time.Time, level, msg string, attrs ...Attr) []byte {
	dst = t.UTC().AppendFormat(dst, "2006-01-02T15:04:05.000Z")
	dst = append(dst, " level="...)
	dst = append(dst, level...)
	dst = append(dst, " msg="...)
	dst = appendText(dst, msg)
	for _, a := range attrs {
		dst = append(dst, ' ')
		dst = append(dst, a.Key...)
		dst = append(dst, '=')
		if a.isNum {
			dst = strconv.AppendInt(dst, a.num, 10)
		} else {
			dst = appendText(dst, a.str)
		}
	}
	return append(dst, '\n')
}

func appendText(dst []byte, s string) []byte {
	if s == "" || !plain(s) {
		return strconv.AppendQuote(dst, s)
	}
	return append(dst, s...)
}

func plain(s string) bool {
	for i := range len(s) {
		if c := s[i]; c <= ' ' || c > '~' || c == '"' || c == '=' {
			return false
		}
	}
	return true
}
