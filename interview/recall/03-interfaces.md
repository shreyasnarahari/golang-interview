# Methods, interfaces and embedding

### 03.01 What is the difference between a value receiver and a pointer receiver method?

Level 1

### 03.02 Can a struct value satisfy an interface if its method has a pointer receiver?

Level 2

### 03.03 Why does `m["k"].Inc()` fail to compile when `Inc` has a pointer receiver and `m` is a `map[string]Counter`?

Level 2

### 03.04 If an outer struct and its embedded struct both define a method `Name()`, which one wins, and what if two embedded structs both define it?

Level 2

### 03.05 Explain the runtime structure of `itab` in `iface`.

Level 3

### 03.06 What is the difference between `iface` and `eface` in the runtime, and why does the distinction exist?

Level 3

### 03.07 How does struct field alignment affect memory usage, and how do you optimize it?

Level 3

### 03.08 Your team keeps shipping bugs where a function returns a concrete error type. Show us the compile-time trick to keep a type honest against an interface, and explain why the typed-nil bug still slipped through.

Level 3

### 03.09 Profile shows allocations inside our hot path where we pass small structs as `any` into a logger. Why does that allocate, and what would you change?

Level 3
