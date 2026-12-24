// Package logline writes log records as text, without allocating.
//
//  1. Append adds one line to dst, in this format, and returns the extended slice:
//
//     2026-12-24T10:00:00.000Z level=info msg=hello user=42
//
//     The time is in UTC with milliseconds. Then come the level, the message and the
//     attributes in the given order, separated by one space, and a newline.
//
//  2. A message or a string value is written as it is if it consists of printable
//     ASCII characters without space, '"' and '='. Otherwise, and if it is empty, it is
//     written in the form of strconv.Quote. So a line has exactly one newline, at its
//     end, whatever the strings contain.
//
//  3. If dst has enough capacity, Append does not allocate.
//
//  4. Append does not change what is in dst already.
package logline

import "time"

// Attr is a named value: a string or an integer.
type Attr struct {
	Key   string // written as it is
	str   string
	num   int64
	isNum bool
}

// String returns a string attribute.
func String(key, value string) Attr { return Attr{Key: key, str: value} }

// Int returns an integer attribute.
func Int(key string, value int64) Attr { return Attr{Key: key, num: value, isNum: true} }

// Append adds one line to dst.
func Append(dst []byte, t time.Time, level, msg string, attrs ...Attr) []byte {
	panic("TODO: implement Append")
}
