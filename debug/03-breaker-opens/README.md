# 03. The breaker that opens for no reason

There are two complaints about one circuit breaker. The first team says that it opens about once a day, although their service had only a handful of failures, hours apart. The second team runs a service that had an outage. They say that every time it had almost recovered, a wave of requests knocked it over again.

```bash
go run ./debug/03-breaker-opens/show
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/03
```
