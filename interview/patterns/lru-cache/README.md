# An LRU cache with deadlines

**Time: 35 minutes**, with the tests.

A cache in front of a database. It holds a fixed number of entries, and throws away the one that was not used for the longest time. Entries also expire.

The contract is in [`lru.go`](lru.go).

```bash
make try U=patterns/lru-cache
```

## Then they ask

1. Expired entries that nobody asks for stay in memory. Is that a problem, and what would you do?
2. The lock shows up in a profile. What next?
3. A key expires that thousands ask for. What happens?

[Answers](../../answers/patterns/lru-cache/README.md)
