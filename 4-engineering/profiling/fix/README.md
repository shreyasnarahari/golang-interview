# Fix: the commit that made the search slow

The search was fast until this commit. It was reviewed and approved. The tests pass, and the code is shorter.

> **search: simplify the ranking**
>
> - Move the scoring into a function of its own. It takes the query as the user has typed it, so that it can be tested alone.
> - Sort all hits instead of keeping a list of the best k. That is one line, and the sort in the standard library is fast.

Do not begin with the code. Begin with a measurement that you can repeat later:

```bash
go test -run '^$' -bench . -count 10 ./4-engineering/profiling/fix | tee /tmp/old.txt
go test -run '^$' -bench Search -cpuprofile /tmp/cpu.out -o /tmp/search.test ./4-engineering/profiling/fix
go tool pprof -top -cum /tmp/search.test /tmp/cpu.out
```

Change **one thing at a time**, measure again into `/tmp/new.txt`, and compare:

```bash
.bin/benchstat /tmp/old.txt /tmp/new.txt     # make tools installs it
```

Write `RESULTS.md` with four headings: `## Hypothesis` (what you expected before you looked), `## Profile` (what it showed), `## Change`, and `## Benchstat` (the table, with 10 samples or more).

**The gate:** `Search` is at least 2.5 times as fast, with the same results. Both parts of the commit have to be undone for that. Adding documents must not become slower by more than 5%, as shown by your table. The grader allows 40%, because it shares the machine with other work.

```bash
make check L=profiling
```
