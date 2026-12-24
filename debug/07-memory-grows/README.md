# 07. The memory that grows with one user

The session service needs more memory every day and is restarted every night. The number of active sessions is constant. The team suspects the map, because "maps in Go never shrink", and has already replaced it once.

```bash
go run ./debug/07-memory-grows/show
go run ./debug/07-memory-grows/show /tmp/heap.out && go tool pprof -top /tmp/heap.out
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/07
```
