# Debug: the country that does not exist

Now and then, in the first moments after a deployment, a request fails with "unknown country NL". The table has contained NL since the first version. Once, the process crashed at the start with `fatal error: concurrent map read and map write`. The code has a mutex, and it has always worked in the tests.

```bash
go run ./2-concurrency/memory-model/debug/show
```

Run it a few times. If it crashes instead of printing a number, you have seen the second symptom.

1. Repair `countries.go`. The table must still be loaded once and only when it is needed, and calls after the first must not wait for each other.
2. Write `regression_test.go`. It has to fail on the original. Think about what your test needs in order to fail *every* time.
3. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`. Name the rule of the memory model that your repair relies on.

```bash
make debug U=memory-model/debug
```
