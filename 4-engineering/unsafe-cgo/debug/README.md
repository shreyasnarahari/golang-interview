# Debug: the words that nobody has added

> The search index gives numbers to words, and gets the words back later. Since the "GC optimisation" in the last release, a query sometimes returns a word that nobody has ever added, or an empty one. It happens on servers that have been running for some minutes, never in the unit tests, and never on a laptop with a small index. `go vet` is clean, the race detector reports nothing. Yesterday, one server ended with `fatal error: found bad pointer in Go heap`.

Find the cause in [`symbols.go`](symbols.go), and repair it. The interface has to stay. The garbage collector should still have little to do: there is a safe way to have millions of words without millions of pointers.

1. Repair the program.
2. Write `regression_test.go`, with a test that fails on the original and passes with your version.
3. Write `DIAGNOSIS.md` with the parts `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=unsafe-cgo/debug
```
