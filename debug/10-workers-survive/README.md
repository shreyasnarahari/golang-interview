# 10. The workers that survive

A service has its context cancelled at shutdown, and then should end. It does not. After the time limit, the platform kills it. A developer added a call of `Stop`. Now it ends most of the time, but sometimes with a panic, when a last request comes in at the wrong moment.

```bash
go run ./debug/10-workers-survive/show
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/10
```
