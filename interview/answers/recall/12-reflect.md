# Reflection and unsafe: answers

### 12.01

`unsafe.Sizeof(x)` returns the size in bytes of the variable's type as a **`uintptr` compile-time constant** — it does not evaluate `x`. It counts only the fixed-size part: `unsafe.Sizeof("hello")` is 16 (the string header: pointer + length on 64-bit), not 5. Alongside it: `unsafe.Offsetof(structField)` gives a field's byte offset and `unsafe.Alignof(x)` the alignment requirement. Sizes depend on architecture and field ordering/padding, so never hard-code them.

**Then ask:** Why can reordering struct fields shrink `unsafe.Sizeof` of a struct? What is the size of an empty struct `struct{}`?

### 12.02

Reflection costs come from: (1) **dispatch through interfaces and runtime type metadata** — every field access goes through `reflect.Value` indirection instead of a compiled offset; (2) **allocations** — boxing values into interfaces (`v.Interface()`) and building `Value` wrappers escape to the heap; (3) **lost optimizations** — the compiler cannot inline or constant-fold reflected calls, and `Call` on a `Method` uses a generic trampoline (similar in spirit to FFI). Benchmarks typically show reflected field access several times slower than direct access. Mitigations: cache `reflect.Type`/`StructField` lookups once (as `encoding/json` does per type), precompute method `Value`s, generate code instead (`go generate`, like `easyjson`), or restrict reflection to init/warmup paths rather than per-request hot loops.

**Then ask:** Why does `encoding/json` pay reflection cost on every marshal — and how do `json.Marshaler` and code generation change that? How would you measure reflection overhead (`go test -bench`, `-gcflags=-m` for escapes)?

### 12.03

Internally a `reflect.Value` is `{typ, ptr, flag}`. The `flag` word packs the `Kind` plus permission bits: `flagRO` (read-only) and `flagAddr` (addressable). `ValueOf(x)` receives `x` boxed into an interface; the `Value` refers to that copy, which no one else can name, so `reflect` leaves `flagAddr` unset — allowing mutation would change only an unnameable copy. **[implementation, Go 1.27]** `(&x).Elem()` walks through the pointer to memory that `x` itself occupies; since that memory is reachable by ordinary assignment, `Elem` sets `flagAddr`. `CanSet()` is exactly "`flagAddr` and not `flagRO`". `flagRO` has a different purpose: it marks a value that was reached through an unexported struct field, even through a pointer — which is why serializers need `unsafe` to set private fields (and why doing so breaks inlining/aliasing assumptions).

**Then ask:** How do libraries like `encoding/json` handle unexported embedded structs? Why does `v.Interface()` on a value with `flagRO` panic instead of returning a copy?

### 12.04

`checkptr` is compiler instrumentation that inserts runtime checks at conversions from `unsafe.Pointer` to a typed pointer, and at pointer arithmetic. It is enabled automatically by `-race` and `-msan` builds, or by hand via `-gcflags=all=-d=checkptr=1`. Level `=2` has the same checks. It also makes every variable whose address is converted to `unsafe.Pointer` escape to the heap, where the runtime knows the bounds of each object, so that the checks find more. **[implementation, Go 1.27]** It catches:

1. **Arithmetic escaping the object**: converting a pointer that no longer points into the original allocation (e.g. walking past the end of a slice).
2. **Misaligned pointers to types that contain pointers**, such as a `**int` at an odd address. A `*uint64` at an odd address is *not* reported.
3. **Forged header fields**: since Go 1.17, misuse of `unsafe.Slice`/arithmetic that produces out-of-bounds views.

It does **not** catch an object that the collector has freed (an address kept as a `uintptr`), use-after-free of C memory, races, or type-punning to a *wrong but in-bounds* type — that still requires ASan/valgrind (`-asan`, supported for cgo since Go 1.18) or careful review. Standard CI for unsafe-heavy packages: `go test -race -gcflags=all=-d=checkptr=2 ./...`.

**Then ask:** Which `unsafe.Pointer` misuses remain undetectable by checkptr? How does `-asan` complement checkptr for cgo code?
