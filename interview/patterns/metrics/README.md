# A registry for counters

**Time: 30 minutes**, with the tests.

Every request increases some counters, from many goroutines. Once in 15 seconds, somebody reads them all.

The contract is in [`metrics.go`](metrics.go).

```bash
make try U=patterns/metrics
```

## Then they ask

1. One counter is increased by 64 cores at the same time. The profile shows Add. Why, and what now?
2. How would you measure durations?
3. Is Snapshot consistent?

[Answers](../../answers/patterns/metrics/README.md)
