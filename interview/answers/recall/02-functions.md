# Defer, panic and recover: answers

### 02.01

Arguments (and the receiver, for deferred method calls) are evaluated **immediately when the `defer` statement executes**, not when the deferred call runs:
```go
i := 0
defer fmt.Println(i) // prints 0
i = 99
```
To see the *final* value, defer a closure instead — closures capture variables, so `defer func() { fmt.Println(i) }()` prints 99. Only the function value and its argument list are snapshotted early.

**Then ask:** If you `defer file.Close()`, when is the `file` receiver evaluated, and why does that matter if you reassign `file` later?

### 02.02

The caller sees 42:
```go
func f() (r int) {
	defer func() { r = 42 }()
	return 0
}
```
Execution order: `return 0` assigns 0 to the named result `r`, then deferred functions run (the closure assigns 42), then control returns to the caller with the final value of `r`. Without the named result, `return 0` would copy the value out and the deferred closure could not affect it.

**Then ask:** What happens if instead of a closure you write `defer fmt.Println(r)` — which value prints?

### 02.03

`recover()` only works when it is called **directly** by a function on the deferred-call stack. If the deferred function calls `helper()` and `helper()` calls `recover()`, the recover returns `nil` and the panic keeps unwinding — verified behavior: the process still crashes. The fix is to inline the recover call in the deferred function itself, or pass the recovered value onward:
```go
defer func() {
	if r := recover(); r != nil { handlePanic(r) }
}()
```

**Then ask:** Given this constraint, how do libraries like HTTP frameworks structure their per-request panic recovery?

### 02.04

For functions whose `defer` statements are **not inside loops** (and number at most 8), the compiler eliminates `_defer` struct allocations by emitting the deferred calls inline at each return point, with a bitmask tracking which defers are active. A defer inside a loop still goes through the runtime and allocates its record on the heap (`runtime.deferproc`), because the number of records is not known at compile time. **[implementation, Go 1.27]** Go 1.13 had already moved the records of other defers to the stack, for about 35ns per defer. Open-coding cut that to about 1ns — which is why modern Go style guides say defer is fine even in hot paths, as long as it is not in a loop.

**Then ask:** Why can't defers inside loops be open-coded, and what goes wrong if you `defer rows.Close()` in a loop?

### 02.05

Before Go 1.21, `panic(nil)` caused `recover()` to return `nil` — indistinguishable from "no panic happened", which broke the universal `if r := recover(); r != nil` guard. Since Go 1.21, `panic(nil)` produces a non-nil `*runtime.PanicNilError` (whose message is "panic called with nil argument"), so the guard works. Verified on current Go: `recover()` returns a non-nil `*runtime.PanicNilError`. The old behavior can be restored with `GODEBUG=panicnil=1`.

**Then ask:** Name another GODEBUG-controlled behavior transition from recent Go releases (e.g. `http2xconnect`, `randseednop`, `gotypesalias`).

### 02.06

The new panic starts a fresh unwinding sequence that *replaces* the old one: remaining deferred functions still run in LIFO order, and a later `recover()` sees only the **new** panic value — the original panic value is lost unless you captured it earlier. So in cleanup code that can fail (e.g. `defer f.Close()` where Close can panic), prefer returning errors over panicking, or explicitly chain: recover first, then re-panic with both values wrapped. If no deferred function recovers the replacement panic, the process crashes with the new value.

**Then ask:** How would you preserve both panic values — e.g. with `fmt.Errorf("cleanup failed during panic %v: %w", orig, cerr)`?

### 02.07

`runtime.Goexit()` terminates the **calling goroutine** only, but unlike a panic it is not an error: all deferred functions still run (verified — deferred calls execute normally), `recover()` inside them returns `nil` because there is no panic, and other goroutines keep running. If the *main* goroutine calls Goexit (or returns while others run Goexit patterns leaving none runnable), the runtime throws a fatal deadlock error. Real use: terminating a worker goroutine cleanly while guaranteeing its defers run; it also underlies how `testing.T.FailNow` works (it calls Goexit, which is why FailNow must be called from the test's own goroutine).

**Then ask:** Why must `t.FailNow()` be called from the test goroutine rather than a helper goroutine?

### 02.08

No. Panics unwind the stack of the specific goroutine where the panic occurred; there is no cross-goroutine recovery. If any goroutine panics without its own deferred `recover()`, the runtime prints the stack of the goroutine that panicked (of all goroutines with `GOTRACEBACK=all` **[documented]**), and the entire process exits — regardless of how many other goroutines are healthy. The robust pattern is to give every spawned goroutine its own recovery boundary:
```go
go func() {
	defer func() {
		if r := recover(); r != nil { report(r) }
	}()
	work()
}()
```
Frameworks like net/http do exactly this per connection/request.

**Then ask:** How would you propagate a child's failure to the parent without crashing — channels, `errgroup`, or context?

### 02.09

Combine a named error result with a deferred recover that writes into it:
```go
func handle(req *Request) (resp *Response, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic handling request: %v", r)
		}
	}()
	return process(req)
}
```
Key points interviewers probe: the result parameter **must be named** (otherwise the deferred closure cannot affect what the caller receives); since Go 1.21 `panic(nil)` yields a non-nil `*runtime.PanicNilError`, so the `r != nil` check is safe; and you should log the stack (`debug.Stack()`) before swallowing the panic, or you lose debuggability. This belongs at trust boundaries only — do not blanket-recover inside ordinary code.

**Then ask:** Why does this break if you change the signature to unnamed returns `(resp *Response, _ error)`? Where would you *not* want this pattern?
