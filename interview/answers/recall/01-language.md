# Values, strings, slices and maps: answers

### 01.01

Every declared-but-uninitialized variable gets a well-defined zero value: `0` for all numeric types, `false` for `bool`, `""` for `string`, and `nil` for pointers, slices, maps, channels, functions, and interfaces. Because of this, `var s strings.Builder` or `var mu sync.Mutex` is immediately usable without a constructor.

**Then ask:** Which of these types can be used right after `var` declaration without initialization — a slice, a map, a `sync.Mutex`? (Slice: yes for reads/append; map: no, writes panic; Mutex: yes.)

### 01.02

`byte` is an alias for `uint8` (a raw unit of memory/UTF-8 data); `rune` is an alias for `int32` (a single Unicode code point). A rune literal uses single quotes (`'世'`); its value is the code point number. One rune may occupy 1–4 bytes when UTF-8 encoded.

**Then ask:** What does `"héllo"[1]` return — a byte or a rune? (A byte: indexing a string yields `uint8`.) How do you count characters instead of bytes in a string? (`utf8.RuneCountInString` or `len([]rune(s))`.)

### 01.03

The zero value of both is `nil`. A `nil` slice has `Len=0, Cap=0, Data=nil`; appending to it works and allocates a backing array. A `nil` map is read-only: `v := m[k]`, `len(m)`, `delete(m, k)`, and `for range` are all safe (return zero value / 0 / no-op), but writing `m[k] = v` panics with `assignment to entry in nil map`. Always create maps with `make(map[K]V)` or a literal before writing.

**Then ask:** How do you distinguish "key absent" from "key present with zero value"? What does `var m map[K]V` vs `m := map[K]V{}` differ in?

### 01.04

`len` is the number of elements the slice currently exposes (indexes `0..len-1`); `cap` is the number of elements from the start of the slice to the end of the backing array — how far it can grow in place before `append` must reallocate. You can index only up to `len`, but you can reslice up to `cap` (`s = s[:cap(s)]`).

```go
s := make([]int, 3, 8) // len=3, cap=8
s = append(s, 1, 2)    // len=5, cap=8 — no reallocation
```

**Then ask:** What are len/cap after `s := make([]int, 0, 100)` and then one append? Can `cap` ever be less than `len`?

### 01.05

`len("你好")` returns **6** — the number of bytes (each CJK character takes 3 UTF-8 bytes) — while `utf8.RuneCountInString` returns **2**, the number of code points. A `for range` loop over a string decodes UTF-8 on the fly: the index advances by byte offset and the value is a `rune`. Slicing by bytes (`s[:2]`) can split a multi-byte rune and produce invalid UTF-8, which decoders render as the Unicode replacement character (U+FFFD).

**Then ask:** How would you reverse a string containing multi-byte characters without corrupting it? (Convert to `[]rune`, reverse, convert back.) What is `[]rune(s)` of an invalid UTF-8 string?

### 01.06

A constant declared without an explicit type (like `const x = 3.5` or the literal `42`) is *untyped*: it carries a kind (integer, float, rune, string, bool) and arbitrary precision, but no concrete type. It only acquires a type at the point of use — it is converted to whatever type the context demands, if representable. So `3.5` can become a `float32` but not an `int`. When context forces a type without giving one (e.g. passing `42` to `fmt.Println`), the *default type* kicks in: `int`, `float64`, `rune`, `string`, or `bool`.

```go
const x = 3.5        // untyped float constant
var f32 float32 = x  // OK: representable as float32
// var i int = x     // compile error: constant 3.5 truncated to integer
```

**Then ask:** What type does `fmt.Println(42)` see — and what about `fmt.Println('a')`? (Default types: `int` and `rune`/`int32`, so it prints `97`.) Why is this mechanism preferable to C-style implicit conversions?

### 01.07

Each direction allocates and copies: `[]byte(s)` copies the string's bytes into a new mutable slice, and `string(b)` copies the slice's bytes into a new immutable string. Neither is a "cast" — you get an independent copy, so mutating the slice afterward never affects the string. Two consequences: converting a large byte slice to string just to compare or store it is a real cost, and the copy is exactly what guarantees string immutability. If you only need a read-only view, prefer keeping `[]byte` and using `bytes.Equal` etc. (The compiler does elide the copy in a few provably safe spots, e.g. a `m[string(b)]` map *lookup*.)

**Then ask:** Why must `string(b)` copy at all — what invariant would break otherwise? (String immutability: the slice could be mutated later.) How would you do a zero-copy conversion, and why is it dangerous? (`unsafe.String`/`unsafe.Slice` since Go 1.20 — you take ownership of the immutability contract yourself.)

### 01.08

The caller sees element mutations (`s[0] = x`) because both headers point at the same backing array, but does **not** see appended elements: `append` may grow the caller's local header (or reallocate), and the caller's `len` is unchanged. Even if no reallocation happens, the new element sits beyond the caller's `len`.

```go
func mutate(s []int) {
	s[0] = 99        // visible to caller
	s = append(s, 7) // invisible: caller's len/cap unchanged
}
```
If the callee needs to return a grown slice, it must `return s`.

**Then ask:** When does `append` write into the shared backing array vs. allocate a new one — and why is that an aliasing hazard? How would you defensively copy a slice (`slices.Clone`)?

### 01.09

`delete` marks slots empty (pre-1.24: clears bucket entries; go1.24+ Swiss tables: marks the slot empty or leaves a tombstone), but the allocated bucket/group storage stays so future inserts don't pay reallocation. A map never shrinks its storage. **[implementation, Go 1.27]** One that grew to millions of entries keeps that footprint after deleting everything. Fixes: periodically rebuild the map (copy live entries into a fresh map), shard it so individual shards can be dropped, or store pointers so the per-slot overhead stays small.

**Then ask:** Does the same apply to slices — how do you release a backing array? How do tombstones in Swiss tables interact with this?

### 01.10

The runtime seeds each iteration with a random start (pre-1.24: random bucket + offset; go1.24+: random group/offset in the Swiss table), so two `for range` loops over the same map usually produce different orders. This is intentional: it prevents developers from depending on hash or insertion order, which would break whenever the map grows and rehashes. Consequences: never serialize a map by ranging if you need deterministic output — collect keys, `slices.Sort` them, then emit. Note also that adding/removing entries during iteration may or may not surface those entries in that same loop.

**Then ask:** How would you dump a map in sorted key order? Is it safe to delete keys while ranging over the map?

### 01.11

A concurrent write with any other access can trigger a **fatal error** — `fatal error: concurrent map writes` or `concurrent map read and map write`. This is deliberately not an ordinary panic: `recover()` cannot catch it; the process dies. Detection is best effort. **[documented]** A flag in the map shows that another goroutine was in the middle of a write. That does not mean that the table is corrupted, and an unlucky race that the flag misses goes unreported, so a program that does not crash may still be wrong. Concurrent reads alone are fine. Detect races in tests with `go test -race`. Fixes: guard with `sync.Mutex`/`sync.RWMutex`, or use `sync.Map` for the narrow cases it wins (write-once/read-many caches, disjoint key sets per goroutine).

**Then ask:** When is `sync.Map` actually faster than a mutex-guarded map, and when is it slower? Why does the runtime make this fatal instead of returning an error?

### 01.12

A string value is a 16-byte header — a pointer to an immutable byte array (8 bytes) plus a length (8 bytes) — with no capacity field, since strings are immutable and never grow. This is why passing a string copies only the header, and why `s[:5]` is O(1) (a new header sharing the same data). `reflect.StringHeader` exposes this shape but is deprecated as of Go 1.20: its `Data uintptr` field does not keep the backing array alive for the GC. The modern, safe replacements are `unsafe.String(ptr, len)` / `unsafe.StringData(s)` / `unsafe.Slice` / `unsafe.SliceData`, which keep the value typed as a pointer through conversion.

```go
// conceptual runtime layout (not buildable as-is; uintptr is not GC-safe here)
type stringHeader struct {
	data *byte // 8 bytes: pointer to backing array
	len  int   // 8 bytes: length in bytes
}
```

**Then ask:** Why can `unsafe.String(&b[0], len(b))` be a data-corruption bug even if the lengths are right? (The returned string aliases the slice; mutating the slice later violates string immutability, breaking map keys, string equality caches, etc.) Given the header layout, why is `len(s)` O(1) but counting runes O(N)?

### 01.13

Untyped constants are evaluated by the compiler in *arbitrary* precision (the spec mandates at least 256 bits of precision for numeric constants), so `1 << 100` is a perfectly valid untyped integer constant even though no machine integer holds it. It only fails when you force it into a concrete type that cannot represent it: `var i int = 1 << 100` is a compile error ("constant ... overflows int"), while `var f float64 = 1 << 100` compiles (it rounds to the nearest float64). A fun corollary: constant float math is exact, so `const c = 0.1 + 0.2; c == 0.3` is **true**, while the same comparison on runtime `float64` variables is **false** (0.30000000000000004). This also makes `len("abc")` a constant usable in array lengths: `var a [len("abc")]int`.

**Then ask:** What is the type of `big` if you write `fmt.Println(big)` and it overflows `int`? (Compile error — the default type `int` cannot hold it; you must convert explicitly.) How would you print `big` exactly? (Convert to `*big.Int` via `new(big.Int).Lsh(big.NewInt(1), 100)` — you cannot name the constant directly into `big.Int`, so the API is used instead.)

### 01.14

Normally `string(b)` allocates and copies. But the compiler recognizes a few conversion patterns where the result cannot escape — most notably a map **lookup** `v := m[string(b)]` (and comma-ok / delete / key-comparison forms) — and rewrites them to hash and compare the bytes directly, with zero allocations (verifiable via `go test -bench -benchmem`: 0 allocs/op for lookups). An **assignment** `m[string(b)] = v` must store the key, so it genuinely materializes a string and allocates (1 alloc/op). Since Go 1.20 you can also hand-roll the zero-copy form with `unsafe.String(&b[0], len(b))`, but then you own the immutability contract: if `b` is later mutated or freed, the map's keys corrupt silently.

**Then ask:** How would you prove the allocation difference to a skeptic? (Benchmark with `-benchmem`, or `go build -gcflags=-m` escape analysis.) What other conversion patterns does the compiler optimize? (e.g. ranging over `string(b)` without using the bytes slice, and `string(b) == "..."`-style comparisons in some versions.)

### 01.15

The third index sets the capacity of the result explicitly to `max - low`, bounding how far the sub-slice can grow in place. This prevents a later `append` on the sub-slice from silently overwriting elements of the parent backing array — a nasty aliasing bug when handing out sub-slices from a shared buffer.

```go
s := []int{1, 2, 3, 4, 5}
sub := s[1:3:3] // len=2, cap=2. append(sub, 99) forces reallocation,
                // so s[3] is NOT clobbered (a plain s[1:3] would allow it)
```
Typical uses: parsers/tokenizers handing out slices of a shared input, and defensive APIs that must guarantee callers can't mutate the original buffer via append.

**Then ask:** What is the runtime cost of the third index? How does this compare with `slices.Clone` as an aliasing fix?

### 01.16

Since Go 1.18 (`runtime.nextslicecap`): if the requested length already exceeds double the old capacity, the new capacity is the requested length. Otherwise capacity **doubles while below 256 elements**, then transitions smoothly toward **1.25x** growth via `newcap += (newcap + 3*256) >> 2` until it fits. The result is then rounded up to the next memory size class, so observed capacities aren't the "clean" 1,2,4,8 sequence — e.g. a 256→512→848→1280→1792→2560 progression for `[]int`. Two practical corollaries: (1) growth is still amortized O(1) with bounded waste, but the waste factor shrinks for large slices; (2) never hard-code expected capacities — preallocate with `make([]T, 0, n)` when the final size is known to skip all intermediate copies. The compiler may also pre-grow slices when it can prove consecutive appends, so microbenchmarks can show even larger first capacities.

**Then ask:** Why does growth need to be superlinear at all (amortized analysis)? What happens to the old backing array, and when does the GC reclaim it?

### 01.17

Go 1.24 made Swiss tables (`internal/runtime/maps`, formerly `GOEXPERIMENT=swissmap`) the default, replacing hmap/bmap. Key mechanics **[implementation, Go 1.27]**: storage is **groups of 8 slots**; each group has an 8-byte **control word** where each byte marks empty/deleted or holds **H2 — the low 7 bits** of the slot's hash. Lookup compares all 8 control bytes **in parallel** with bitwise tricks (SIMD-accelerated on amd64), so one probe effectively checks 8 slots at once; only on an H2 match (~0.7% false-positive rate) is the full key compared. The upper 57 bits (H1) pick the starting group, and collisions resolve by **quadratic probing across groups** — no overflow buckets. The load-factor ceiling rose from 6.5 to **7/8 (87.5%)**. Deleting from a full group leaves a **tombstone** (`ctrlDeleted`) so probe chains stay intact; inserts reuse tombstones first. Incremental growth is preserved via **extendible hashing**: a directory of tables, each covering part of the hash space, so only one small table rehashes at a time (up to `maxTableCapacity`). Net effects vs. pre-1.24: less memory at a high load, and no long chains of overflow buckets. How much faster it is depends on the size of the map and on whether the key is there, so measure.

**Then ask:** Why can a Swiss table never be 100% full (probe-sequence invariant)? Which pre-1.24 facts remain true — iteration randomization, concurrent-access fatal errors, no shrink on delete?
