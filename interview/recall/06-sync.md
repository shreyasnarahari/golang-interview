# Package sync

### 06.01 What is the difference between `sync.Mutex` and `sync.RWMutex`, and when would you choose each?

Level 1

### 06.02 What is the difference between starvation mode and normal mode in `sync.Mutex`?

Level 2

### 06.03 What is wrong with calling `wg.Add(1)` inside the goroutine instead of before `go`?

Level 2

### 06.04 If the function passed to `sync.Once.Do` panics, does the `Once` consider itself done? What about `sync.OnceFunc`?

Level 2

### 06.05 Why is the condition of a `sync.Cond` checked in a `for` loop, and when do you use `Signal` versus `Broadcast`?

Level 2

### 06.06 How does `sync.Map` work internally to avoid lock contention?

Level 3

### 06.07 How does `sync.RWMutex` prevent writer starvation, and why can recursive read-locking deadlock?

Level 3

### 06.08 How does `sync.Pool` work internally, and why can items disappear at any time?

Level 3

### 06.09 In a fan-in/pipeline design, who should close the output channel, and what leaks if you get shutdown wrong?

Level 3

### 06.10 What happens if you pass a `sync.Mutex` by value to a function, and how would you catch it?

Level 3

### 06.11 When would you use `sync.Map` over `sync.Mutex` + a plain map on a hot metadata path?

Level 3
