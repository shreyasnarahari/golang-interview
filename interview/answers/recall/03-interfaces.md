# Methods, interfaces and embedding: answers

### 03.01

A value receiver `func (t T) M()` operates on a copy of the value; mutations inside the method are lost. A pointer receiver `func (t *T) M()` operates on the original value and can mutate it. Rules of thumb: use pointer receivers when the method mutates state, when the struct is large (avoid copying), or when the struct contains a no-copy field like `sync.Mutex`; value receivers are fine for small immutable types like `time.Time`. Be consistent: if any method needs a pointer receiver, usually all should use one.

**Then ask:** What happens if you mix receiver types and then assign the value to an interface? Why does copying a `sync.Mutex` cause bugs?

### 03.02

No. The method set of `T` contains only value-receiver methods; the method set of `*T` contains both pointer- and value-receiver methods. So `var _ I = T{}` fails to compile when `I`'s method is declared on `*T`, while `var _ I = &T{}` works. The compiler lets you *call* a pointer method on an addressable value `t.M()` by implicitly rewriting it to `(&t).M()`, but interface assignment requires the method to be in the static method set — no implicit address-taking happens there.

**Then ask:** Why can you call a pointer method on an addressable value but not store that value in an interface? What is the method set of an interface type itself?

### 03.03

Map index expressions are not addressable — the runtime may relocate or copy bucket entries, so taking `&m["k"]` is forbidden. Calling a pointer-receiver method requires an addressable receiver, so the compiler rejects it (modern toolchains say `cannot call pointer method Inc on Counter`). Fixes: make the map store pointers (`map[string]*Counter`), or copy the value out, mutate, and write it back:
```go
c := m["k"]
c.Inc()
m["k"] = c
```

**Then ask:** Is a struct field reachable through a pointer addressable (e.g. `p.Field.M()`)? Why are slice elements addressable when map values are not?

### 03.04

The shallowest method wins: the outer struct's own `Name()` shadows the promoted one (which remains reachable explicitly via `a.B.Name()`). With two embedded structs at the *same depth* both providing `Name()`, the selector `a.Name()` is ambiguous and is a **compile error** — you must disambiguate with `a.B1.Name()` or `a.B2.Name()`. This differs from C++ multiple inheritance's runtime surprises: Go resolves everything statically at selection time.

**Then ask:** If the ambiguous method is part of an interface the outer struct must satisfy, does it still satisfy the interface? (No — ambiguity means no promotion, so satisfaction fails.)

### 03.05

A non-empty interface value is an `iface`: `{tab *itab, data unsafe.Pointer}`. The `itab` stores:
1. `inter *interfacetype`: description of the interface type.
2. `_type *_type`: description of the concrete type stored in the value.
3. `hash uint32`: copy of `_type.hash` for fast type-switch/assertion comparisons.
4. `fun [1]uintptr`: variable-length array (declared size 1, allocated to fit) of code pointers to the concrete methods that implement the interface's methods.

`itab` pairs are computed once per (interface, concrete type) combination and cached in a global hash table, so conversions after the first are cheap lookups. A dynamic call is essentially `itab.fun[i](data)` — one extra indirection versus a static call, which is why the compiler devirtualizes hot calls when it can prove the concrete type (and PGO profiles help it do so).

**Then ask:** Why can't `fun` pointers point directly at value-receiver methods when the interface holds a pointer? (Method wrappers.) What does a type switch compile down to? (Comparing `itab`/`hash`, or sequential type comparisons.)

### 03.06

`eface` backs the empty interface `any` and is `{_type *_type, data unsafe.Pointer}` — no `itab` is needed because there are no methods to dispatch. `iface` backs non-empty interfaces and carries the `itab`. Both are two words wide (16 bytes on 64-bit), and `data` is always a pointer. A value that is itself pointer-shaped (a pointer, map, channel, function, or a struct or array holding just one of these) is stored in `data` directly. Any other value is *boxed*: copied to memory that `data` points to, usually on the heap. Size does not matter, so a plain `int` is boxed too. **[implementation, Go 1.27]** There are exceptions that do not allocate, such as constants, integers below 256, and boxes that do not escape. `iface` converts to `eface` cheaply; the reverse requires a type assertion that rebuilds/looks up an `itab`.

**Then ask:** Why does `fmt.Println(intSlice)` copy the slice header but not the backing array? Why does storing a word-sized `int` in `any` allocate, when a pointer of the same size does not?

### 03.07

Each field is placed at an offset that is a multiple of its alignment (its size for basic types, capped at the word size), and the struct's total size is padded to a multiple of its largest field's alignment. Ordering fields largest-to-smallest minimizes padding. Verified on amd64:
```go
type Bad struct {           // 24 bytes
	a bool  // +7 padding
	b int64
	c bool  // +3 padding, so that d is aligned
	d int32
}
type Good struct {          // 16 bytes
	b int64
	d int32
	a, c bool
}
```
Savings multiply across slices/arrays of structs (24→16 bytes per element is a 33% reduction and better cache density). Tools: `unsafe.Sizeof`/`unsafe.Alignof` to check, and the `fieldalignment` analyzer (from `golang.org/x/tools`, available via golangci-lint's `govet`) to find waste automatically. Caveat: for false-sharing-sensitive concurrent code you sometimes *add* padding deliberately (e.g. cache-line padding).

**Then ask:** Why is a struct's size rounded up to its largest alignment? When would you deliberately insert padding instead of removing it?

### 03.08

The compile-time compliance check is a package-level declaration with no runtime cost:
```go
var _ MyInterface = (*MyStruct)(nil)
```
If `*MyStruct` ever stops implementing `MyInterface` (e.g. a renamed method), the build fails immediately with a clear message. But it does **not** protect against the typed-nil bug: `var e *MyErr = nil; return e` from a function returning `error` compiles fine (the method set matches) yet produces a non-nil interface wrapping a nil pointer, so `err != nil` checks pass and `err.Error()` can panic. Defenses: always return the literal `nil` from error paths, have constructors return the interface type directly, and lint for returning concrete nils.

**Then ask:** Why does `var _ MyInterface = MyStruct{}` (value form) sometimes fail where the pointer form passes? How would you write a test that catches a typed-nil return?

### 03.09

An interface value is two words: (type, data pointer). Unless the concrete value is itself pointer-shaped, it is copied to the heap so `data` can point at it, however small it is **[implementation, Go 1.27]** — that's the allocation, visible via `go build -gcflags=-m` ("escapes to heap"). Fixes, in order of preference: (1) switch to `slog`, whose `LogAttrs`/`slog.Int` etc. pass values as `slog.Value` — a union representation that avoids boxing for common kinds; (2) pass pointers (`*T` is stored in the interface directly, without a copy) if sharing is acceptable; (3) replace the `any` parameter with a generic function or a typed method so no interface conversion happens at all; (4) accept the allocation, keep it small with small structs, and pool buffers with `sync.Pool` for the surrounding machinery. Verify each step with benchmarks and the allocation counts from `testing.B.ReportAllocs`.

**Then ask:** Why doesn't passing a pointer box? How does `slog.Value` avoid the allocation for ints and strings?
