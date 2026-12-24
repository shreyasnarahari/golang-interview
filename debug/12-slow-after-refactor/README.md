# 12. The report that became slow

Last week, somebody cleaned up the report package: one long function became three short files. The review found nothing to criticise, and the output is identical, byte for byte. Since then, the nightly report takes many times longer, and the garbage collector is busy all night.

```bash
go run ./debug/12-slow-after-refactor/show
go run ./debug/12-slow-after-refactor/show /tmp/mem.out
go tool pprof -sample_index=alloc_space -top /tmp/mem.out
```

Write down which function you suspect after reading the code, before you look at the profile. Then compare.

The goal: at most a tenth of the bytes for each event, and the same output. The team likes the three files, so keep them.

1. Find the cause. Collect evidence before you change anything.
2. Repair `program.go`. You may change all three files.
3. Write `regression_test.go`. It has to fail on the original.
4. Write `DIAGNOSIS.md` with the headings `## Root cause`, `## Evidence` and `## Why this fix is enough`.

```bash
make debug U=debug/12
```
