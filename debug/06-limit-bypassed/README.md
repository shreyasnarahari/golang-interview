# 06. The limit that can be bypassed

One client makes many times more requests than its limit allows. It does nothing unusual, except that it sends a burst, waits a little, and sends the next one. A client that sends all the time is limited correctly.

```bash
go run ./debug/06-limit-bypassed/show
```

The contract is in the comment at the top of [`program.go`](program.go). The background job is necessary. Without it, the service would remember every client that it has ever seen.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/06
```
