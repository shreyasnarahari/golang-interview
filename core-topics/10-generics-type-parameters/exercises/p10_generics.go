package exercises

// Stack represents a generic LIFO stack.
// It is NOT safe for concurrent use; guard it with a sync.Mutex if shared across goroutines.
type Stack[T any] struct {
	items []T
}

// Push puts item on top of the stack.
func (s *Stack[T]) Push(item T) {
	panic("TODO: implement Push")
}

// Pop removes the top item and returns it, or returns the zero value and false
// if the stack is empty. The stack must not keep a popped item reachable, so that
// the garbage collector can free it.
func (s *Stack[T]) Pop() (T, bool) {
	panic("TODO: implement Pop")
}

// Deduplicate returns the distinct elements of slice, in the order in which they
// first appear. It does not modify slice.
func Deduplicate[K comparable](slice []K) []K {
	panic("TODO: implement Deduplicate")
}
