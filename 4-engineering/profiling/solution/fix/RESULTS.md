# Results

## Hypothesis

The commit sorts all hits to return ten. With 5,000 documents and about 400 hits, the sort should be the largest part. Expected gain from keeping only the best ten: about half of the time.

## Profile

The hypothesis was wrong in its order. In the CPU profile (`-top -cum`), `score` has 60%, and the sort about 20%. Inside of `score`, `strings.Fields` and the allocation of its result take as long as the search itself. The query is taken apart 5,000 times, always with the same result. The memory profile says the same: 5,014 allocations for each search, one per document.

## Change

Two changes, measured one after the other:

1. Take the query apart once, before the loop, and pass the words to `score`: 557 µs → 240 µs.
2. Keep only the best `k` hits, in order: 240 µs → 163 µs.

An index from words to documents would be faster still. It would also make `Add` slower and need more memory. For 5,000 documents and 0.2 ms, there is no reason to do that.

## Benchstat

```
         │   old.txt   │               new.txt               │
         │   sec/op    │   sec/op     vs base                │
Search-8   557.3µ ± 9%   162.7µ ± 3%  -70.81% (p=0.000 n=10)
Add-8      926.6µ ± 2%   939.4µ ± 3%        ~ (p=0.315 n=10)

         │    old.txt     │               new.txt                │
         │      B/op      │     B/op      vs base                │
Search-8   225.517Ki ± 0%   1.078Ki ± 0%  -99.52% (p=0.000 n=10)

         │    old.txt    │                new.txt                │
         │   allocs/op   │  allocs/op   vs base                  │
Search-8   5014.000 ± 0%    6.000 ± 0%  -99.88% (p=0.000 n=10)
```

Go 1.27.5, linux/amd64, Intel i5-10300H, `-count 10 -benchtime 200ms`. On an idle machine, but without a fixed clock rate.
