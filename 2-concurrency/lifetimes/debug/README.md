# Debug: the upload service that grows

A service adds up numbers from uploaded files. Its memory grows by a few megabytes a day, and the graph of its goroutine count only ever goes up. A restart helps. Nobody has found a request that fails in an unexpected way: bad files are rejected with the right error.

```bash
go run ./2-concurrency/lifetimes/debug/show
go run ./2-concurrency/lifetimes/debug/show goroutineleak    # the profile, since Go 1.27
```

The first command shows that something stays behind. The second one shows what, and where it is stuck. Read the profile before you read `pipeline.go`: in a real service, it is what leads you to the file.

1. Repair `pipeline.go`. `Sum` must still use its workers, and it must still return early, without parsing the rest of a large file.
2. Write `regression_test.go`. It has to fail on the original.
3. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=lifetimes/debug
```
