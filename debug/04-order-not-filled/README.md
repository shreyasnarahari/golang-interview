# 04. The order that is not filled

A customer wants to buy at 30,500. Somebody else has been offering to sell at 30,000 for an hour. Both see each other's order on the screen, and nothing happens. The engineer on duty says that the tests are green and that matching works: they have just traded with themselves, on an empty test system.

```bash
go run ./debug/04-order-not-filled/show
```

The contract is in the comment at the top of [`program.go`](program.go).

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/04
```
