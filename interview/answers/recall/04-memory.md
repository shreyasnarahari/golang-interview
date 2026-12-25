# Stack, heap and escape analysis: answers

### 04.01

`new(T)` allocates zeroed memory for any type `T` and returns a `*T`; it does no initialization beyond zeroing. `make` works only on slices, maps, and channels, and returns an initialized (ready-to-use) value of that type — e.g. a slice with a backing array or a map with buckets.
```go
p := new(int)        // *int pointing at a zeroed int
s := make([]int, 10) // []int with len 10 and a live backing array
```
A `new([]int)` result is a pointer to a nil slice — you can't index it without further initialization.

**Then ask:** Does `new(T)` always allocate on the heap? Why does `make` not exist for structs?

### 04.02

A compile-time analysis the Go compiler performs to decide whether a variable can live on the stack or must "escape" to the heap. If the compiler can prove a reference never outlives its function's stack frame, it stack-allocates it; otherwise it heap-allocates it. You inspect the decisions with `go build -gcflags="-m"`.

**Then ask:** Name two constructs that force an escape. Is escape analysis done at run time or compile time?

### 04.03

`fmt.Println(a ...any)` takes variadic `any` (`interface{}`). Storing a concrete value in an interface requires a boxed copy of the value that the interface's data word points to, and because the compiler cannot prove that boxed copy stays local (the call is opaque and may retain it), the value is moved to the heap. Even plain constants show this: `go build -gcflags="-m"` reports `42 escapes to heap` for `fmt.Println(42)`. Hot paths should use typed logging (e.g. `slog.Int`) or avoid printing to keep values on the stack.

**Then ask:** Does this apply to small ints too, or only structs? How could you verify the escape yourself?

### 04.04

It is completely safe — Go has no dangling pointers to locals. Escape analysis detects that the variable outlives the frame and silently allocates it on the heap, so the returned pointer stays valid. The cost is a heap allocation plus future GC work, which is why returning a value instead of a pointer is often faster for small structs.
```go
func mk() *Point {
	p := Point{1, 2}
	return &p // compiler reports: moved to heap: p
}
```

**Then ask:** If returning a pointer is safe, when would you choose to return a value instead? What does the `-gcflags="-m"` output look like for this function?

### 04.05

Not since Go 1.25. If the slice does not escape, the compiler reserves 32 bytes in the frame and checks the size at run time: up to 32 bytes the backing array is on the stack, and beyond that it comes from the heap. **[implementation, Go 1.27]** You can see `make([]byte, n) does not escape` in `-gcflags="-m"` output. The escape decision still dominates — if the slice is returned or stored somewhere long-lived, it goes to the heap regardless of size.

**Then ask:** What are the cutoffs for a `make` with a constant size (64 KiB) and for a declared array (128 KiB)? How would you prove the stack allocation happens?

### 04.06

When the pointer forces the struct to escape to the heap. Copying a small struct (a few words) within the stack is nearly free, while taking its address may push it through the heap allocator and make it GC-tracked. Pointers also add indirection (cache misses) and make the aliasing analysis harder for the compiler. Rule of thumb: pass small, immutable structs by value; use pointers for large structs, when mutation must be visible to the caller, or when the type carries a no-copy field like a mutex.

**Then ask:** How does this advice interact with method receiver choice? How would you measure which is faster for a specific struct?

### 04.07

Every goroutine starts with a small stack (at least 2 KiB; since Go 1.19 the runtime adapts the starting size to the average stack in use **[implementation, Go 1.27]**) that grows dynamically by allocating a larger segment and copying the old frames over, up to a default maximum of 1 GB (64-bit). This copying is why Go can run millions of goroutines, and it is also why the compiler must know every pointer into a stack frame precisely (pointer maps in the stack maps) — a pointer that cannot be tracked safely is forced to the heap. Escape analysis is the compile-time side of the same story: objects too large for a stack slot (over 128 KiB) are moved to the heap outright, reported as `too large for stack` by `-gcflags="-m -m"`.

**Then ask:** Why can't Go move a stack if an untracked pointer (e.g. from `unsafe.Pointer` misuse) points into it? What happens when a goroutine exceeds the 1 GB stack limit?

### 04.08

Escape analysis runs after inlining, so an inlinable function's "escaping" local may not escape at a particular call site once the body is spliced into the caller's frame. Verified behavior:
```go
func mk() *Point { return &Point{1, 2} } // inlinable (cost < 80)

a := mk().X // inlined: "&Point{...} does not escape" — no allocation
```
The same call to a `//go:noinline` version reports `&Point{...} escapes to heap`. Practical consequence: keeping hot helper functions under the inliner budget (cost 80) can eliminate heap allocations; conversely, `//go:noinline` in benchmarks can hide allocations your production binary actually performs.

**Then ask:** Why does `-gcflags="-m"` sometimes report an escape inside `mk` yet no allocation at the call site? How do you check whether a function was inlined?

### 04.09

The compiler caps a single non-escaping stack variable at 128 KiB (131072 bytes). One byte over and escape analysis reports `too large for stack` and moves the object to the heap — regardless of whether any reference leaves the frame. This limit is for declared variables. Implicit ones, such as `make` with a constant size, `new` and `&T{}`, have a limit of 64 KiB, and `make([]byte, n)` with a variable `n` uses the stack only up to 32 bytes. **[implementation, Go 1.27]** The rationale is bounding worst-case stack growth: a 128 KiB cap keeps frame sizes compatible with the small starting stacks goroutines have.

**Then ask:** How would you confirm the exact cutoff on your toolchain? Why is a per-object cap needed at all, given stacks already grow dynamically?

### 04.10

Escape analysis is interprocedural: the compiler computes an escape "summary" per parameter — visible in `-m` output as `p does not escape` or `leaking param: p` — and callers use those summaries to decide whether an argument may stay on the stack. So passing `&x` to a plain function whose parameter is proven non-escaping keeps `x` local, no inlining required. The analysis breaks down where the callee is unknown at compile time: interface method calls, function values, reflection, and values sent through channels or stored into maps/globals — in those cases the compiler must assume the reference leaks and escapes it to the heap. Use `-gcflags="-m -m"` to see the escape *flow* (`flow: {heap} ← &x:`) naming the exact assignment chain responsible.

**Then ask:** Why does storing a pointer into a channel force an escape? How do generics (gcshape stenciling) change this picture, if at all?

### 04.11

Run `go build -gcflags="-m"` (works with `go test` too). Key messages: `moved to heap: x` means local `x` is heap-allocated because its address outlives the frame; `x escapes to heap` means a value (often a parameter or boxed interface argument) is allocated on the heap; `does not escape` is the good outcome; `leaking param: p` marks a parameter whose summary says it flows to the result or heap, which callers then use. `can inline f with cost 14` plus `inlining call to f` tell you inlining happened — which can retroactively un-escape a callee's locals. Add a second `-m` (`-gcflags="-m -m"`) to get the escape *flow*: a chain like `flow: {heap} ← &x: from &x (returned)` naming the exact statement responsible. For whole-module noise control, scope it: `go build -gcflags="mypkg=-m -m" ./...`.

**Then ask:** Why might `-m` output differ between two builds of identical source (hint: inlining and compiler version)? How would you keep a critical allocation from regressing in CI?
