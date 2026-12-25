// Package sortkey encodes values so that their order is kept.
package sortkey

import "errors"

// ErrInvalid says that a key was not made by Encode.
var ErrInvalid = errors.New("sortkey: invalid key")

// Encode encodes a list of values, each a string, an int64, a float64, a bool or nil. It
// panics if there is any other type, and for a float64 that is not a number.
//
//  1. bytes.Compare(Encode(a...), Encode(b...)) has the same sign as the comparison of a and
//     b, element by element. If one is the beginning of the other, the shorter one is first.
//  2. Values of different types are ordered nil, bool, int64, float64, string. false is
//     before true, strings are compared as bytes, and -0 is the same as 0.
//  3. Encode(a...) is the beginning of Encode(b...) if and only if a is the beginning of b.
//     So all keys whose first columns are given lie together.
//  4. Decode is the opposite.
func Encode(values ...any) []byte {
	panic("TODO: implement Encode")
}

// Decode returns the values in a key. For anything that Encode does not produce, it returns
// ErrInvalid.
func Decode(key []byte) ([]any, error) {
	panic("TODO: implement Decode")
}
