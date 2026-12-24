# Build: the tests of a cache

[`cache.go`](cache.go) is finished and correct. Its comment makes ten promises. Write `cache_test.go` so that it notices when a promise is broken.

```bash
make tests U=testing/build            # 10 broken versions; you need 8
make tests U=testing/build HINTS=1
```

The grader first runs your tests on the correct cache, three times, in random order and with `-race`. A test that fails there does not count, however many broken versions it rejects.

Take the promises one at a time. For each one, ask what a careless implementation would do, and write the test that tells the two apart. Two or three of the ten need `testing/synctest`.
