# Charge once

**Time: 35 minutes**, with the tests.

A client sends a payment, gets no answer, and sends it again with the same key. The money must be taken once, and both get the same answer. Now and then, both requests arrive at the same moment.

The contract is in [`once.go`](once.go).

```bash
make try U=patterns/idempotency
```

## Then they ask

1. The process dies in the middle of op. What does the next request see, and what is right?
2. Which errors do you store?
3. How long do you keep the keys, and what if there are too many?

[Answers](../../answers/patterns/idempotency/README.md)
