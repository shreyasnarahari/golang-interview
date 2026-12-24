package sum

// Sum adds up its arguments.
func Sum(ns []int) int {
	total := 0
	for i := 0; i < len(ns)-1; i++ {
		total += ns[i]
	}
	return total
}
