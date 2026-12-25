# A rate limiter per client

**Time: 35 minutes**, with the tests.

An API allows each client a number of requests per second, with a burst. There are millions of clients, and most of them come once.

The contract is in [`limiter.go`](limiter.go).

```bash
make try U=patterns/rate-limiter
```

## Then they ask

1. The service runs on 20 machines. What changes?
2. What is the difference between this and a window that allows 100 requests per minute?
3. What does the client get when it is refused?

[Answers](../../answers/patterns/rate-limiter/README.md)
