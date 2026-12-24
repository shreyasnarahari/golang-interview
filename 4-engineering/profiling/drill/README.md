# Drill: which numbers can you trust?

**1. Four benchmarks.** Read [`bench_test.go`](bench_test.go). Which ones measure what their names say? Run them afterwards, and look for numbers that cannot be true:

```bash
go test -run '^$' -bench . -benchmem ./4-engineering/profiling/drill
```

**2. A table.** `benchstat` has compared three functions, each with 10 samples before and after a change:

```
         │   old.txt   │               new.txt               │
         │   sec/op    │   sec/op     vs base                │
Search-8   557.3µ ± 9%   162.7µ ± 3%  -70.81% (p=0.000 n=10)
Add-8      926.6µ ± 2%   939.4µ ± 3%        ~ (p=0.315 n=10)
Delete-8   5.104n ± 1%   5.226n ± 1%   +2.39% (p=0.001 n=10)
```

**3. Two profiles.** A new version of a program takes as long as the old one. Something in it has become slower, and something else faster:

```bash
go run ./4-engineering/profiling/drill/profiles /tmp/profiles
go tool pprof -top -cum -diff_base /tmp/profiles/old.pprof /tmp/profiles/new.pprof
```

**4. Four counters.** Four goroutines each add to a counter of their own, with `atomic.Int64.Add`. In one program, the counters are elements of one array, next to each other. In the other, they are 128 bytes apart.

```bash
make predict L=profiling      # writes drill/predictions.json; replace each null
make measure L=profiling      # you need 9 of 11
```

The answers are in [`../solution/drill/README.md`](../solution/drill/README.md).
