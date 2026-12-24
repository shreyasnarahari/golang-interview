# Fix: a correct program that allocates too much

`Sum` in [`traffic.go`](traffic.go) is correct. For a log of 10,000 lines, it makes about 30,000 allocations. Measure first:

```bash
go test -bench . -benchmem ./3-runtime/allocation/fix
go test -bench . -memprofile /tmp/mem.out -o /tmp/fix.test ./3-runtime/allocation/fix
go tool pprof -sample_index=alloc_objects -list 'traffic.Sum' /tmp/fix.test /tmp/mem.out
```

**The gate:** at most a tenth of the original's allocations and bytes, and the same results and the same errors for every input. Lines may have any length.

```bash
make check L=allocation
```
