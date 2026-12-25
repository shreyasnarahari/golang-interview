# A pool that ends properly

**Time: 35 minutes**, with the tests.

Jobs come from outside and are done by a fixed number of workers. When the service stops, what was accepted has to be finished.

The contract is in [`pool.go`](pool.go).

```bash
make try U=patterns/worker-pool
```

## Then they ask

1. A job calls Submit on its own pool. When does that go wrong?
2. How many workers?
3. Do you need a pool at all?

[Answers](../../answers/patterns/worker-pool/README.md)
