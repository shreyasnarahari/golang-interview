package exercises

// SafeAppend3Index returns the elements src[start:end] followed by valToAppend.
// It must not write to src's backing array, not even beyond len(src), and the
// result must not share memory with it.
func SafeAppend3Index(src []int, start, end int, valToAppend int) []int {
	sub := src[start:end:end] // no spare capacity, so append must reallocate
	return append(sub, valToAppend)
}

// InvertMap returns a map from each value of m to its key. If several keys have
// the same value, one of them is kept, and it is not specified which.
func InvertMap(m map[string]int) map[int]string {
	res := make(map[int]string, len(m))
	for k, v := range m {
		res[v] = k
	}
	return res
}
