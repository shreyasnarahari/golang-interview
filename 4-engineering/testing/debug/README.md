# Debug: the suite that fails sometimes

`registry` is correct. Its tests always pass on a quiet laptop. In CI, about one run in ten failed, and never the same test twice in a row, so the team got used to pressing "re-run". Then somebody added `-shuffle=on`, and now most runs fail. The proposal on the table is to remove `-shuffle=on` again.

```bash
go test -count=1 ./4-engineering/testing/debug                  # passes
go test -count=1 -shuffle=on ./4-engineering/testing/debug      # run this a few times
```

There are three separate causes. Find all of them, and repair `registry_test.go`. Do not change `registry.go`, and do not delete what a test checks: the grader runs your suite in 5 processes with a random order each, and then against 4 broken versions of the registry.

Write the three causes and your evidence for each in `DIAGNOSIS.md`. Then:

```bash
make tests U=testing/debug
```

The write-up to compare yours with is in [`../solution/debug/`](../solution/debug/).
