# Fan out, and give up in time

**Time: 30 minutes**, with the tests.

A search asks several backends at the same time. Some are slow, some fail. The user gets what is there when the time is up, and learns which backends are missing.

The contract is in [`fanout.go`](fanout.go).

```bash
make try U=patterns/fan-out
```

## Then they ask

1. A backend ignores its context. What happens to your function, and how do you protect yourself?
2. How would you use the first good answer, and cancel the others?
3. Backends are slow now and then. How do you improve the p99 without asking everybody twice?

[Answers](../../answers/patterns/fan-out/README.md)
