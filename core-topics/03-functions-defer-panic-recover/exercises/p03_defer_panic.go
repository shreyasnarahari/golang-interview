package exercises

// SafeExecute calls fn. It returns nil if fn returns normally.
//
// If fn panics with value v, SafeExecute recovers and returns an error with the
// text "recovered panic: " followed by v. If v is itself an error, the returned
// error wraps it, so that errors.Is and errors.As still work.
func SafeExecute(fn func()) (err error) {
	panic("TODO: implement SafeExecute")
}

// IncrementWithDefer returns val*2 + 10. A deferred function must add the 10, by
// modifying the named result.
func IncrementWithDefer(val int) (result int) {
	panic("TODO: implement IncrementWithDefer")
}
