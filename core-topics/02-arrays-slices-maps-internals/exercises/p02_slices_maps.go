package exercises

// SafeAppend3Index returns the elements src[start:end] followed by valToAppend.
// It must not write to src's backing array, not even beyond len(src), and the
// result must not share memory with it.
func SafeAppend3Index(src []int, start, end int, valToAppend int) []int {
	panic("TODO: implement SafeAppend3Index")
}

// InvertMap returns a map from each value of m to its key. If several keys have
// the same value, one of them is kept, and it is not specified which.
func InvertMap(m map[string]int) map[int]string {
	panic("TODO: implement InvertMap")
}
