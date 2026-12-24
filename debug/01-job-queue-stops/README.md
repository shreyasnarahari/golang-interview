# 01. The job queue that stops

CI sometimes hangs for ten minutes and is then killed by its timeout. It happens more often on days when an external service is down and many jobs fail. In production, a restart helps for a while. The CPU is idle while the queue is stuck.

```bash
go run ./debug/01-job-queue-stops/show
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/01
```
