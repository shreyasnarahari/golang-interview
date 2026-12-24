# 09. The client that needs all of the memory

The server was killed three times last night because it ran out of memory. There were never more than ten connections. The access log, which has one line per command, shows nothing unusual. It ends in the middle of a quiet minute.

```bash
go run ./debug/09-one-client/show
```

The protocol is in the comment at the top of [`program.go`](program.go). The product owner agrees to this addition: a line has at most 64 KiB, including its newline. A client that sends a longer one gets `ERR line too long`, and the connection is closed.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/09
```
