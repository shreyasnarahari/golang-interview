# A work queue without duplicates

**Time: 40 minutes**, with the tests.

A controller compares what should be with what is, for each object. Events come in bursts: the same object changes ten times in a second. Each change must be noticed, but one run after the last change is enough, and two runs for the same object at the same time are forbidden.

The contract is in [`reconcile.go`](reconcile.go).

```bash
make try U=patterns/reconciler
```

## Then they ask

1. One key fails for ever. Does it harm the others?
2. The process starts again. What was in the queue is gone. Is that a problem?
3. You run two replicas for availability. What now?

[Answers](../../answers/patterns/reconciler/README.md)
