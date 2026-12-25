# unsafe and cgo: when you leave the guard rails

Go makes promises about memory: a pointer leads to a living object of its type, a slice does not reach further than its array, a string does not change. `unsafe` turns these promises into duties of yours, and cgo hands them to a C compiler. Both are sometimes right. Neither is ever the first idea.

**The first question** is what it saves, measured in the program and not in a benchmark of the conversion. The second is whether the duties fit into one function with a comment. If they spread, the answer is no.

## What the collector sees

An `unsafe.Pointer` is a pointer: it keeps its object alive. A `uintptr` is a **number**. It keeps nothing alive, and is not adjusted when a stack moves. **[documented]** Nearly every bug with `unsafe` begins with an address that is kept as a number.

So the way through a number has to be **one expression**: `unsafe.Pointer(uintptr(p) + offset)`. Better, forget about it and use `unsafe.Add(p, offset)`.

The documentation of [`unsafe.Pointer`](https://pkg.go.dev/unsafe#Pointer) lists six patterns that are allowed. Everything else is not, even if it works today. The most important ones:

1. Convert `*T1` to `*T2`, if T2 is not larger and has the same layout in memory. That is how `math.Float64bits` works.
2. Convert to `uintptr` to print or compare, and never back.
3. Arithmetic in one expression, within the same object. One byte behind its end is already wrong.
4. `reflect` and `syscall`, with their own rules.

## The modern functions

`unsafe.String`, `unsafe.StringData`, `unsafe.Slice`, `unsafe.SliceData` and `unsafe.Add` replace all tricks with `reflect.StringHeader`. Things to know:

- `unsafe.String(p, n)` promises that the bytes **never change** while the string exists. A map finds a key whose bytes have changed under no name at all.
- The memory of a string constant is read-only. A write ends the program, and nothing can recover it. **[implementation]**
- A slice made from a pointer has a length and a capacity. If the capacity is too large, `append` writes into somebody else's data.
- **Alignment:** a `uint64` lives at a multiple of 8. An address in the middle of a buffer may be something else. On amd64 it works nevertheless, on other machines it can end the program, and atomic operations always need it. Check with `uintptr(p) % unsafe.Alignof(x)`.
- **Byte order:** a view shows the numbers in the order of the machine. A file has the order of its format.

## What the tools find

| | finds | does not find |
|---|---|---|
| `go vet` | a `uintptr` that is converted back | the same with a detour |
| `checkptr`, part of `-race` | views and arithmetic that lead into another object, a misaligned pointer to something with pointers | an object that has been freed, a misaligned number |
| `-asan` | reads and writes outside of an object, in Go and in C, and use after `free` in C | addresses that are kept as numbers |
| fuzzing | the inputs with which the others have something to find | |

The quiz measures the first two. No tool proves that your code is right. If `go vet` complains, and you find a form with which it does not, then you have broken the smoke detector.

## cgo

`import "C"` with a comment above it, and `C.f(x)` calls C. The price:

- **Per call,** some 30 ns, against 1 or 2 for a call in Go. **[implementation, Go 1.27]** The stack has to be changed, and the scheduler has to know. So do not call C for every element. Collect, and hand over a batch.
- **For each build,** a C compiler, for every system that you build for. No simple cross-compilation, longer builds, and no static program without effort.
- **While it runs,** a call that blocks takes a whole thread. A panic does not cross C, unless it began in a callback. A mistake in C ends the process, and no `recover` helps.

### Who owns the memory?

C knows nothing about the collector. The [rules](https://pkg.go.dev/cmd/cgo#hdr-Passing_pointers) **[documented]**:

- C may use a Go pointer **during the call**. The memory is kept alive and does not move.
- That memory must not contain other Go pointers, unless they are pinned with a **`runtime.Pinner`**. The runtime checks it at each call, and ends the program.
- C must not **keep** a Go pointer after the call, unless it is pinned. This is *not* checked.
- If C has to keep something of yours, for a callback for example, give it a number: **`cgo.Handle`**. Whoever creates a handle has to delete it, or it is a leak.
- What C has allocated, you have to free. Exactly once, and not while somebody uses it.

For the last point, use `Close`, and in addition `runtime.AddCleanup` for those who forget it. The cleanup must not refer to the object, or it never runs. And it can run as soon as nobody uses the object *any more*, which can be in the middle of the last method, after it has read its C pointer. A `runtime.KeepAlive(s)` at the end prevents that.

## Before you do it

- Is there a version without it that is fast enough? The compiler recognises `binary.LittleEndian.Uint64(b)` and makes one load of it. `string(b)` as a map key or in a comparison does not allocate.
- Is the gain in the *program* more than 10%?
- Do all duties fit into one function, with a comment that says why each one is met?
- Do the tests run with `-race` and `-asan`, and is there a fuzz target?
- Who maintains it when you are gone?

## What you may rely on

**Guaranteed:**

- The patterns in the documentation of `unsafe.Pointer`.
- The rules for passing pointers to C, and that memory does not move during a call.

**True today, but not promised:**

- The size and the layout of strings, slices, maps and interfaces.
- That objects on the heap do not move. Stacks do.
- Which mistakes `checkptr` notices, and what a call of C costs.

## Read next

- [Package `unsafe`](https://pkg.go.dev/unsafe) and [command `cgo`](https://pkg.go.dev/cmd/cgo), both short
- [`runtime.Pinner`](https://pkg.go.dev/runtime#Pinner), [`cgo.Handle`](https://pkg.go.dev/runtime/cgo#Handle) and [`runtime.AddCleanup`](https://pkg.go.dev/runtime#AddCleanup)
- [cgo is not Go](https://dave.cheney.net/2016/01/18/cgo-is-not-go) by Dave Cheney. Old, and still true
