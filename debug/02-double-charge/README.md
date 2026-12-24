# 02. The double charge

A few customers a day are charged twice for one order. The client sends an idempotency key with each request, and the logs show the same key both times. Support has noticed that it happens to people with a bad connection, whose client repeats the request after a moment.

```bash
go run ./debug/02-double-charge/show      # a few times
```

In the real system, a charge takes about a second. The contract is in the comment at the top of [`program.go`](program.go). All three points count.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/02
```
