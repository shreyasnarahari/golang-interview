# Smaller structs

**Time: 25 minutes**, with the tests.

A service has 200 million small structs in memory. Somebody says that the order of the fields matters. How much, and how do you find the best order without trying all of them?

The contract is in [`layout.go`](layout.go).

```bash
make try U=patterns/struct-layout
```

## Then they ask

1. Would you sort the fields of all structs like that?
2. When is a larger struct faster?
3. 200 million of them. What else would you do?

[Answers](../../answers/patterns/struct-layout/README.md)
