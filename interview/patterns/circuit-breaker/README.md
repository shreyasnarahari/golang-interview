# A circuit breaker

**Time: 35 minutes**, with the tests.

A service that you call is down. Each of your requests waits for its timeout, and yours pile up. After some failures, stop asking for a while, and then find out carefully whether it is back.

The contract is in [`breaker.go`](breaker.go).

```bash
make try U=patterns/circuit-breaker
```

## Then they ask

1. Failures in a row, or a rate of errors?
2. One breaker for all, or one for each what?
3. Where does the breaker belong if you also have retries and a timeout?

[Answers](../../answers/patterns/circuit-breaker/README.md)
