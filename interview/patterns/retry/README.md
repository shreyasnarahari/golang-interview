# Try again, but politely

**Time: 25 minutes**, with the tests.

A call fails now and then. Trying again helps, and it is also how a small outage becomes a large one.

The contract is in [`retry.go`](retry.go).

```bash
make try U=patterns/retry
```

## Then they ask

1. Which calls may be repeated?
2. Three services call each other in a chain, and each tries three times. What happens in an outage?
3. How do you test that this is right?

[Answers](../../answers/patterns/retry/README.md)
