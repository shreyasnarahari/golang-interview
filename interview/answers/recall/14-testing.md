# Tests, tools and modules: answers

### 14.01

`TestMain` runs once per package, wrapping the entire test run — it is for global setup/teardown such as starting a test database container or initializing shared state:
```go
func TestMain(m *testing.M) {
	setup()
	code := m.Run()
	teardown()
	os.Exit(code)
}
```
Key subtleties: you must call `m.Run()` yourself. Since Go 1.15, `TestMain` may simply return, and the result of `m.Run` becomes the exit code **[documented]**, so `defer teardown()` works. If you call `os.Exit` yourself, as above, deferred functions are skipped, and `teardown()` has to come before it. `TestMain` runs even when `-run` filters out every test. There is at most one `TestMain` per package.

**Then ask:** When do `defer` statements in `TestMain` run, and when not? What happens to `TestMain` when you pass `-run TestThatDoesNotExist`?

### 14.02

A fuzz target uses `testing.F`, seeds a corpus with `f.Add(...)`, and defines a property (not a fixed expected value) in `f.Fuzz`:
```go
func FuzzParse(f *testing.F) {
	f.Add("2024-01-02") // seed corpus
	f.Fuzz(func(t *testing.T, s string) {
		v1, err1 := Parse(s)
		if err1 != nil {
			return // invalid input is fine; only crashes/panics matter here
		}
		out := v1.String()
		if _, err2 := Parse(out); err2 != nil { // round-trip property
			t.Fatalf("round trip failed: %q -> %q", s, out)
		}
	})
}
```
Run it with `go test -fuzz=FuzzParse -fuzztime=30s ./...`. The engine is coverage-guided: it mutates inputs to explore new code paths, caches the generated corpus in `$GOCACHE/fuzz`, and writes any failing input to `testdata/fuzz/FuzzParse/` so it becomes a permanent regression test. Without `-fuzz`, the seed corpus runs as ordinary unit tests. `-fuzzminimizetime` controls how long a failing input is shrunk to a minimal reproducer.

**Then ask:** How does Go's coverage-guided fuzzer differ from property-based testing libraries? Where do crash reproducers get stored, and why is that design useful in CI?

### 14.03

`-race` instruments every memory access and synchronization operation with calls into a ThreadSanitizer-derived runtime. Each goroutine carries a vector clock; the runtime maintains shadow memory recording which clock last read/wrote each word, and reports a race when two accesses to the same location (at least one a write) are not ordered by a happens-before edge (channel ops, mutex lock/unlock, `WaitGroup`, atomics all create edges). Cost per the official docs: **memory ≈ 5×–10×** and **CPU ≈ 2×–20×**, scaling with how memory- and sync-intensive the code is — so never ship `-race` binaries to production. Crucially, it only detects races on paths *actually executed* during the run (a race detector pass with low coverage misses races), but it has essentially **no false positives**: a reported race is real. Supported on 64-bit linux/darwin/windows/freebsd (amd64, plus arm64 and a few others on Linux); not available on 32-bit platforms.

**Then ask:** Why can two unsynchronized writes escape detection even under `-race`? Why does the detector have no false positives but plenty of false negatives?

### 14.04

Go uses **Minimal Version Selection**: starting from the main module's `go.mod`, it walks the requirement graph and selects, for each module, the *minimum* version that satisfies every requirement listed anywhere in the graph — the highest of the minimums, never a newer release. Consequences: (1) builds are reproducible without a lockfile because the algorithm is deterministic; `go.sum` only pins *cryptographic hashes*, not versions; (2) adding a dependency can never silently *upgrade* an unrelated module beyond what some requirement demands; (3) `go get -u` / explicit `go get mod@vX.Y.Z` raises a floor by editing the main `go.mod`. npm/Cargo instead run a satisfiability solver that typically picks the *newest* version allowed by each range, which needs a lockfile for reproducibility and permits "another package's range forced a downgrade/duplication" behaviors Go doesn't have. Debug with `go mod graph`, `go mod why -m`, and `go list -m all`.

**Then ask:** Why does Go not need a lockfile, and what does `go.sum` actually guarantee? What happens to the build list when you add a `require` for an older version than one already implied?

### 14.05

Go treats different major versions as *different modules*: `github.com/foo/bar` and `github.com/foo/bar/v2` have distinct import paths and can coexist in one build (a program may import both during a migration). Rationale: an incompatible API change must not silently break dependents through MVS, and Go deliberately encodes the breaking change in the import path so it is visible at every call site. Mechanics: at v2.0.0 the `go.mod` module line must be `module github.com/foo/bar/v2`; tags look like `v2.1.0`. v0 and v1 are exempt from the suffix. The escape hatch `+incompatible` versions exist for pre-modules repos tagged ≥ v2 that never adopted modules. Common migration strategies: keep a `v2/` subdirectory, or branch/retag; and be careful that the *first* v2 tag often ships with a wrong module path — the classic `invalid version: module contains a go.mod file, so module path must match major version` failure.

**Then ask:** What is a `+incompatible` version and when does it appear? How can a codebase depend on both v1 and v2 of the same library during migration?

### 14.06

Unit-test coverage: `go test -coverprofile=coverage.out ./...` then `go tool cover -html=coverage.out` for the annotated source view, or `go tool cover -func=coverage.out` for per-function percentages. `-covermode` selects the counter: `set` (was the statement executed — default), `count` (how many times), `atomic` (count, race-safe, for parallel tests). Since Go 1.20 you can also measure *integration/binary* coverage: build with `go build -cover`, run the real binary against a test environment with `GOCOVERDIR` set, then merge with `go tool covdata`. Why 100% isn't the goal: coverage counts executed statements, not verified behavior — tests that execute code without asserting anything still score; it says nothing about error paths, concurrency interleavings, or boundary inputs; and chasing the number produces brittle mock-heavy tests. Sensible practice: gate on a floor plus *differential* coverage on changed lines in PRs.

**Then ask:** Which `-covermode` would you pick for a test suite run under `-race`, and why? How would you measure coverage of an end-to-end test that runs the compiled binary in Docker?

### 14.07

Layer the techniques. (1) *Table-driven unit tests* for the sequential contract — get/set/delete/eviction edge cases — each case a `t.Run` subtest. (2) *Property checks via fuzzing* (`testing.F`, Go 1.18+): fuzz operation sequences and assert invariants — e.g. after `Set(k,v)`, `Get(k)` returns `v` unless an eviction intervened; `Len()` never exceeds capacity. Run `go test -fuzz=FuzzCache -fuzztime=5m` in nightly CI; crashers land in `testdata/fuzz` as permanent regressions. (3) *Race detector*: `go test -race` with a stress test where many goroutines hammer the cache — catches missing happens-before edges, and any report is a real bug. (4) *Deterministic concurrency testing* with `testing/synctest` (stable in Go 1.25): run the test inside a bubble with a fake clock so time-based eviction tests are instant and deterministic instead of `time.Sleep` flakes. (5) *Benchmarks* with the Go 1.24 `b.Loop()` idiom (replacing `for i := 0; i < b.N; i++`, which the compiler could partially optimize away) to catch performance regressions, plus `-shuffle=on` to expose accidental order dependence between tests.

**Then ask:** Why does `b.Loop()` give more trustworthy benchmark numbers than the classic `b.N` loop? What invariant would you fuzz for an LRU eviction policy?
