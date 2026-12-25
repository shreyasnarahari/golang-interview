# Values, strings, slices and maps

### 01.01 What are the zero values of Go's basic types?

Level 1

### 01.02 What is the difference between `byte` and `rune`?

Level 1

### 01.03 What is the zero value of a slice and a map, and what operations are safe on them?

Level 1

### 01.04 What is the difference between `len` and `cap` of a slice?

Level 1

### 01.05 What do `len("你好")` and `utf8.RuneCountInString("你好")` return, and why do they differ?

Level 2

### 01.06 What are untyped constants in Go, and why does `var f float32 = 3.5` compile while `var i int = 3.5` does not?

Level 2

### 01.07 What happens when you convert between `string` and `[]byte`?

Level 2

### 01.08 Predict the output: a function receives a slice, mutates `s[0]`, then appends — which changes does the caller see?

Level 2

### 01.09 Why does deleting keys from a map not shrink its memory usage?

Level 2

### 01.10 Why is map iteration order randomized in Go?

Level 2

### 01.11 What happens when two goroutines access a map concurrently, and how do you detect it?

Level 2

### 01.12 Describe the in-memory layout of a Go string on a 64-bit architecture.

Level 3

### 01.13 Why does `const big = 1 << 100` compile, and when would using `big` fail?

Level 3

### 01.14 Why does the map lookup `m[string(b)]` not allocate, while `m[string(b)] = v` does?

Level 3

### 01.15 What is full 3-index slicing `s[low:high:max]` and why is it useful?

Level 3

### 01.16 Describe exactly how `append` grows a slice — what is the growth formula in current Go?

Level 3

### 01.17 How did Go 1.24's Swiss-table map redesign change all of this?

Level 3
