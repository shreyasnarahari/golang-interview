# Patterns

Each one has a contract, tests that reject known mistakes, a time, and three questions that usually follow. The solution and the answers are in [`../answers/patterns/`](../answers/patterns/).

```bash
make try U=patterns/rate-limiter
```

| Pattern | What it is really about | Minutes |
|---|---|---|
| **Concurrency** | | |
| [fan-out](fan-out/) | partial results, and nobody left behind | 30 |
| [worker-pool](worker-pool/) | how it ends | 35 |
| [broadcast](broadcast/) | what to do with the slow one | 30 |
| [watch-state](watch-state/) | waiting with a context, without a lost wakeup | 30 |
| [reconciler](reconciler/) | a queue of keys, not of events | 40 |
| **When others fail** | | |
| [retry](retry/) | politeness, and which errors to repeat | 25 |
| [circuit-breaker](circuit-breaker/) | results from a time that is over | 35 |
| [idempotency](idempotency/) | claiming before acting | 35 |
| [error-taxonomy](error-taxonomy/) | errors by what one can do about them | 30 |
| **Memory and data** | | |
| [lru-cache](lru-cache/) | two structures that know each other | 35 |
| [rate-limiter](rate-limiter/) | calculating with time, and a map that grows | 35 |
| [buffer-pool](buffer-pool/) | who owns the memory, and until when | 25 |
| [struct-layout](struct-layout/) | alignment, and why descending order is the best | 25 |
| [versioned-reads](versioned-reads/) | snapshots as numbers, and cleaning up | 35 |
| [sortable-keys](sortable-keys/) | an order that is kept, and proving it | 35 |
| [order-matching](order-matching/) | rules first, then two heaps | 40 |
| **Services** | | |
| [metrics](metrics/) | finding once, counting often | 30 |
| [testable-service](testable-service/) | here you write the tests | 30 |
