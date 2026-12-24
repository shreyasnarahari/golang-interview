# 05. The scan that is out of order

An institute imports its historical weather data. Since then, the chart of the last century has a gap, and the export of "everything until today" lacks the oldest measurements. Every single value can still be read by its key.

```bash
go run ./debug/05-scan-out-of-order/show
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/05
```
