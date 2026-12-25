# Waiting for a change

**Time: 30 minutes**, with the tests.

Many goroutines need the current configuration, and some have to wait until it has reached at least a certain version. They may also lose patience. The textbook answer is `sync.Cond`, which knows nothing about contexts.

The contract is in [`watch.go`](watch.go).

```bash
make try U=patterns/watch-state
```

## Then they ask

1. A thousand changes per second, and ten thousand waiters. What happens?
2. Is it a problem that a waiter does not see version 5, but gets 6?
3. How would you do it with sync.Cond?

[Answers](../../answers/patterns/watch-state/README.md)
