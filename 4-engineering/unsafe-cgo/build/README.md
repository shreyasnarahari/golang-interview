# Build: a reader without copies, and a C library in batches

You need a C compiler (`gcc` or `clang`) for the second part and for the second drill.

## 1. [`records/`](records/records.go)

A buffer holds measurements: a name, and up to millions of `float64`. The numbers in it look exactly like a `[]float64` in memory. So why copy them?

```bash
make try U=unsafe-cgo/build/records
go test -race -fuzz=FuzzReader -fuzztime=30s ./4-engineering/unsafe-cgo/build/records
go test -asan -fuzz=FuzzReader -fuzztime=30s ./4-engineering/unsafe-cgo/build/records
```

Write it without `unsafe` first, until all tests but one pass. Then add the view, in one function.

**The gate is a recommendation.** Run the benchmark, and write half a page into `RECOMMENDATION.md`: should this package use `unsafe`? For which caller does it pay off, and what would you do for the others? "No" is a valid answer, if the numbers support it.

```bash
go test -run='^$' -bench=. -count=10 ./4-engineering/unsafe-cgo/build/records
```

## 2. [`stats/`](stats/stats.go)

A small library in C, [`lib.h`](stats/lib.h), and a wrapper in Go that a user cannot misuse. It collects values and hands them over in batches, frees what C has allocated, and works for several goroutines, although the library does not.

```bash
make try U=unsafe-cgo/build/stats
go test -run='^$' -bench=. ./4-engineering/unsafe-cgo/build/stats
```
