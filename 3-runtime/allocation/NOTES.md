# Allocation: stack, heap, and who decides

An allocation on the stack costs nothing, because the frame exists anyway and goes away with the function. An allocation on the heap costs three times: some tens of nanoseconds to get the memory, work for the garbage collector to find out when it can go, and a cache miss when the new memory is used. Programs that are "slow because of the garbage collector" are nearly always slow because they allocate too much.

## The compiler decides

`new`, `&T{}`, `make` and `var` say nothing about where the value lives. **[spec]** says only that it lives as long as somebody refers to it. The compiler puts it on the stack if it can prove that no reference outlives the function. If it cannot, the value **escapes** to the heap. The analysis is conservative: "I do not know" means heap.

Typical reasons to escape: **[implementation, Go 1.27]**

- A pointer to the value is stored in something that lives longer: a global, a field behind a pointer, a channel, a captured variable of a goroutine.
- It is passed to a function that the compiler cannot see through: a call through an interface or a function value.
- It is converted to an interface and then escapes with it.
- Its size is not known, or too large. The limits are 32 bytes for a `make` with a variable size, 64 KiB for one with a constant size, and 128 KiB for a declared variable.

`go build -gcflags=-m` prints the decisions, `-m=2` also the reasons.

## Why reading -m is not enough

- **Inlining** changes the answer. A constructor that returns a pointer allocates only if it is not inlined. The same function can allocate in one caller and not in another.
- "does not escape" can still mean heap, if the size turns out to be too large at run time.
- It says *where*, and not *how often*. One allocation in a hot loop matters more than twenty at the start.

So use a benchmark with `-benchmem`, or `testing.AllocsPerRun` in a test, and then a profile to find the line. Beware of benchmarks that are inlined with constant arguments: they can show 0 where production has 1.

## Stacks grow

A goroutine starts with a small stack, 2 KiB at least. Since Go 1.19, the starting size follows the average use. **[implementation, Go 1.27]** Each function checks whether there is enough room. If not, the runtime allocates a stack of twice the size, copies everything, and adjusts the pointers into it. So a deep recursion is possible (the limit is 1 GB on 64-bit systems), and a goroutine that needs a deep stack for the first time pays for the copies. The collector shrinks stacks that are mostly empty.

## Size classes

The allocator rounds up to one of 67 size classes: 8, 16, 24, 32, 48, 64, and so on up to 32 KiB. **[implementation, Go 1.27]** A value of 33 bytes uses 48. Objects of a class come from a list that belongs to the current P, so the usual case needs no lock. Very small objects without pointers share a block of 16 bytes. Objects above 32 KiB come from the page heap directly, which is slower.

It follows that shaving off 5 bytes changes nothing, unless it crosses a boundary.

## Layout of a struct

Fields are stored in the order of the source. Each one starts at a multiple of its alignment, and the size is rounded up to the largest alignment. **[implementation]** The specification guarantees only a few minimums. Sort the fields from large to small, and the padding goes away. For ten values this is noise. For fifty million it is gigabytes. `go vet` does not check it, but the `fieldalignment` analyzer does.

There is one case in which padding is good. If two cores write to two variables on the same cache line, the line travels back and forth between them (**false sharing**), although the program shares nothing. A gap of 64 bytes separates them. The `profiling` unit measures this.

## Strings, bytes and maps

- `string(b)` and `[]byte(s)` copy. The compiler leaves the copy out where nobody can notice: in a map lookup `m[string(b)]`, in a comparison, in a `range` over `[]byte(s)`. **[implementation, Go 1.27]**
- `append` to a full slice allocates a larger array and copies. If you know the size, say so with `make([]T, 0, n)`.
- A map is a set of tables with groups of eight slots (a *Swiss table*, since Go 1.24). A control word for each group holds seven bits of each hash, so that one comparison checks eight slots at once. **[implementation, Go 1.27]** A map grows and never shrinks. Deleting makes room for new entries and returns no memory. `clear` does not either.

## sync.Pool

A pool keeps objects for later use, so that they need not be allocated again. It has rules:

- **It is not a cache.** Objects can disappear at any time without notice. **[documented]** The collector clears a pool in two steps: what is not used between two collections goes away. **[implementation, Go 1.27]**
- **Reset** an object when you take it out, or before you put it back. Decide on one of the two.
- **Nobody may use it after `Put`.** That includes slices into its memory. This is the bug of program 11 in another form.
- **Limit what you put back.** One request of 50 MB otherwise leaves a buffer of 50 MB behind.
- **Store pointers.** `Put` takes an `any`, so a slice value would be allocated for the conversion.
- Under `-race`, a pool drops some objects on purpose, to expose code that relies on getting them back. **[implementation, Go 1.27]**

A pool pays off for objects that are large, short-lived and needed all the time. For small ones, it is slower than an allocation. Measure.

## In which order to work

1. Measure, and find the few lines that matter. Usually they are fewer than five.
2. Do not do the work at all: no `Sprintf` for a log line that nobody writes.
3. Let the caller bring the memory: `AppendX(dst []byte, …) []byte` in the style of `strconv`.
4. Allocate once with the right size.
5. Use memory again, within one function first. A pool comes last.

## What you may rely on

**Guaranteed:**

- A value stays valid as long as something refers to it, wherever it lives. Returning `&local` is safe.
- `append` writes into the existing array if the capacity allows it.

**True today, but not promised:**

- Every count of allocations, every limit and every size class in this text. They change from release to release, mostly for the better.

## Read next

- [Diagnostics](https://go.dev/doc/diagnostics) and [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide), with a chapter on removing allocations
- [Faster Go maps with Swiss Tables](https://go.dev/blog/swisstable)
