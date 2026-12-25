# Reading the past

**Time: 35 minutes**, with the tests.

A report reads for minutes while others write. It must see the data as it was when it began, and the writers must not wait. Old versions must not stay for ever.

The contract is in [`versions.go`](versions.go).

```bash
make try U=patterns/versioned-reads
```

## Then they ask

1. Close looks at all keys. What if there are ten million?
2. Somebody forgets to close a snapshot. How do you notice?
3. Two transactions read a snapshot, and both write. What can go wrong?

[Answers](../../answers/patterns/versioned-reads/README.md)
