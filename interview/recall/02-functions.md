# Defer, panic and recover

### 02.01 When are a deferred call's arguments evaluated?

Level 2

### 02.02 Predict the output: a function `return`s 0 but a deferred closure sets the named return to 42. What does the caller see?

Level 2

### 02.03 Why doesn't calling `recover()` inside a helper invoked by the deferred function stop the panic?

Level 2

### 02.04 Explain open-coded defers introduced in Go 1.14.

Level 3

### 02.05 What changed about `panic(nil)` in Go 1.21, and why?

Level 3

### 02.06 What happens if a deferred function itself panics while a panic is already unwinding?

Level 3

### 02.07 What does `runtime.Goexit()` do, and how does it interact with deferred functions and `recover()`?

Level 3

### 02.08 Can a `recover()` in a parent goroutine catch a panic from a spawned child goroutine?

Level 3

### 02.09 We return `error` everywhere and never panic — but a dependency panicked and crashed us in prod. How do you convert panics into errors at API boundaries?

Level 3
