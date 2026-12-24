package exercises

import "fmt"

// SafeExecute calls fn. It returns nil if fn returns normally.
//
// If fn panics with value v, SafeExecute recovers and returns an error with the
// text "recovered panic: " followed by v. If v is itself an error, the returned
// error wraps it, so that errors.Is and errors.As still work.
func SafeExecute(fn func()) (err error) {
	defer func() {
		switch v := recover().(type) {
		case nil:
			// No panic. Since Go 1.21, panic(nil) arrives as a
			// *runtime.PanicNilError and not as nil.
		case error:
			err = fmt.Errorf("recovered panic: %w", v)
		default:
			err = fmt.Errorf("recovered panic: %v", v)
		}
	}()
	fn()
	return nil
}

// IncrementWithDefer returns val*2 + 10. A deferred function must add the 10, by
// modifying the named result.
func IncrementWithDefer(val int) (result int) {
	defer func() {
		result += 10
	}()
	return val * 2
}
