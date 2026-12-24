# 08. The reads that stall

Every hour, for a moment, all requests hang. The dashboards show that this is when the backup runs. The backup had been "fixed" already: it used to take the write lock, and now it takes only the read lock, "so that readers can go on". On the test system, where nobody changes the configuration, that worked.

```bash
go run ./debug/08-reads-stall/show
```

The contract is in the comment at the top of [`program.go`](program.go). A backup of a million values may use some extra memory for its duration.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/08
```
