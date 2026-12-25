# Stack, heap and escape analysis

### 04.01 What is the difference between `new` and `make` in Go?

Level 1

### 04.02 What is escape analysis?

Level 1

### 04.03 Why does passing a local struct to `fmt.Println(x)` cause it to escape to the heap?

Level 2

### 04.04 Is it safe to return a pointer to a local variable in Go? What happens?

Level 2

### 04.05 Does `make([]byte, n)` with a non-constant `n` always allocate on the heap?

Level 2

### 04.06 When can passing a struct by pointer be *slower* than passing it by value?

Level 2

### 04.07 How do goroutine stacks grow in Go, and how does that interact with escape analysis?

Level 3

### 04.08 How does inlining interact with escape analysis? Give a concrete example.

Level 3

### 04.09 `var a [131073]byte` as a local variable escapes, but `[131072]byte` does not. Why?

Level 3

### 04.10 How does the compiler reason about escapes across function boundaries, and where does that reasoning break down?

Level 3

### 04.11 How do you inspect escape analysis decisions, and what do the cryptic `-gcflags="-m"` messages actually mean?

Level 3
