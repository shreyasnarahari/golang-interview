# Keys that sort like their values

**Time: 35 minutes**, with the tests.

A store sorts its keys as bytes. Now you want an index by several columns: city, age, name. Encode the columns so that the order of the bytes is the order of the values.

The contract is in [`sortkey.go`](sortkey.go).

```bash
make try U=patterns/sortable-keys
```

## Then they ask

1. One column has to be sorted in descending order. How?
2. How do you find all people from Berlin, older than 30?
3. Each number takes 9 bytes. Can it be shorter?

[Answers](../../answers/patterns/sortable-keys/README.md)
