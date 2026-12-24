# Drills: testing

The three Go files here are correct. Their tests are not good enough. Improve the tests, and leave the code alone.

1. `median_test.go` cannot fail. Find both reasons.
2. `debounce_test.go` sleeps. Use `testing/synctest`, and check the exact moment at which the function runs.
3. `codec_test.go` is empty. Write fuzz targets, and choose the seeds with care: `go test` runs only those.

```bash
make tests U=testing/drill            # 9 broken versions; you need all 9
make tests U=testing/drill HINTS=1    # says what was wrong with the survivors
```
