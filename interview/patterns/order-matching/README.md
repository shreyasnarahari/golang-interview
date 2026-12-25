# An order book

**Time: 40 minutes**, with the tests.

A small exchange. Buyers and sellers send orders with a price limit and a number of shares. Whoever offers the better price is served first, and at the same price whoever came first.

The contract is in [`book.go`](book.go).

```bash
make try U=patterns/order-matching
```

## Then they ask

1. Where are the locks?
2. How fast can this get, and what would you change first?
3. The process dies. How do you get the book back?

[Answers](../../answers/patterns/order-matching/README.md)
