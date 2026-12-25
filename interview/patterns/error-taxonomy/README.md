# Errors that a caller can act on

**Time: 30 minutes**, with the tests.

A payment library talks to a bank. Its callers have to decide: tell the customer, try again, or wake somebody up. Design the errors so that this decision needs no text comparison, and keep the bank's secrets out of it.

The contract is in [`payerr.go`](payerr.go).

```bash
make try U=patterns/error-taxonomy
```

## Then they ask

1. The errors cross a network. What do you send?
2. You add a new Kind next year. Who breaks?
3. A timeout while charging is Temporary. May the caller try again?

[Answers](../../answers/patterns/error-taxonomy/README.md)
