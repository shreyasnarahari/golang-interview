package exercises

// Stack represents a generic LIFO stack.
// It is NOT safe for concurrent use; guard it with a sync.Mutex if shared across goroutines.
type Stack[T any] struct {
	items []T
}

// Push puts item on top of the stack.
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes the top item and returns it, or returns the zero value and false
// if the stack is empty. The stack must not keep a popped item reachable, so that
// the garbage collector can free it.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	top := s.items[last]
	s.items[last] = zero // the array outlives the shorter slice, so clear the slot
	s.items = s.items[:last]
	return top, true
}

// Deduplicate returns the distinct elements of slice, in the order in which they
// first appear. It does not modify slice.
func Deduplicate[K comparable](slice []K) []K {
	seen := make(map[K]bool, len(slice))
	var res []K
	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			res = append(res, item)
		}
	}
	return res
}
