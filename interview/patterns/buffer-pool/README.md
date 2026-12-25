# A pool of buffers that does no harm

**Time: 25 minutes**, with the tests.

A server builds each response in a buffer. The profile shows that these buffers are most of the garbage. Use them again, without one response ever showing up in another, and without one large response keeping its memory for ever.

The contract is in [`bufpool.go`](bufpool.go).

```bash
make try U=patterns/buffer-pool
```

## Then they ask

1. When does a sync.Pool make a program slower?
2. How would you avoid the last allocation too?
3. Why not a channel with 100 buffers as a pool?

[Answers](../../answers/patterns/buffer-pool/README.md)
