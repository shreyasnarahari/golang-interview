# Debug: the controller that does not go away

A controller is stopped and started again whenever its process gains or loses leadership. After an outage of the API server, during which every request failed, old processes held far more memory than new ones. The number of goroutines had gone up by about a hundred with each change of leadership.

```bash
go run ./2-concurrency/channels-select/debug/show
go run ./2-concurrency/channels-select/debug/show goroutine      # where they are
```

1. Repair `controller.go`. When `ctx` ends, every goroutine has to end soon, and a caller of `Enqueue` must not stay blocked. No request may lose a retry while the controller runs, and a slow retry must not hold up a worker.
2. Write `regression_test.go`. It has to fail on the original.
3. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=channels-select/debug
```
