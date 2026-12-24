# Drill: 14 litmus programs

[`litmus.go`](litmus.go) has 14 short programs. Read each one and decide:

- Is there a **data race**? Then the answer is `racy`.
- If not, **which rule** orders the critical accesses? Name the one that does the work. If a `WaitGroup` only waits for the end of the program, it is not the answer.

```bash
make predict L=memory-model     # writes drill/predictions.json; replace each null
make measure L=memory-model     # you need 13 of 14
```

Then look at the evidence. `go run -race ./2-concurrency/memory-model/drill/run 3` runs program 3. For the racy ones, find the two accesses in the report and say why nothing orders them. "It printed the right result" is not an argument, and neither is a silent race detector.

The reasoning for each program is in [`../solution/drill/README.md`](../solution/drill/README.md).
