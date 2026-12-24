package drill_test

import "testing"

// Drill 3. Write a fuzz target for the property that Decode(Encode(x)) is x, and
// a second one for the promise that Decode never panics. Fuzz arguments cannot be
// slices of strings, so take two strings.
//
// go test runs only the seeds that you add with f.Add. Choose them so that each
// one could break a different careless implementation. Then let the fuzzer look
// for more:
//
//	go test -fuzz FuzzRoundTrip -fuzztime 10s ./4-engineering/testing/drill
func FuzzRoundTrip(f *testing.F) {
	f.Fuzz(func(t *testing.T, a, b string) {})
}
