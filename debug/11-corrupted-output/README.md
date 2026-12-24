# 11. The output that is corrupted

A tool reads a list of hosts and writes a configuration. For the test environment, it works. For production, some hosts appear twice and others not at all. The input file is correct, and the number of records is right.

```bash
go run ./debug/11-corrupted-output/show
```

The contract is in the comment at the top of [`program.go`](program.go). The callers rely on the type `[]byte`, so it has to stay.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/11
```
