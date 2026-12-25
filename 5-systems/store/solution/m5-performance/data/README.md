# Raw samples

Each line is one run of 2 seconds, written by `cmd/loadgen -bench`. The name says the series and the version:

- `base`: M3 as in the reference, one sync for each write
- `gc`: with improvement 1
- `pl`: with improvements 1 and 2
- `delay`: improvement 1, and a pause of 0.5 ms before each sync
- `plain`, `pgo`: like `pl`, in memory, without and with a profile

```bash
.bin/benchstat 1-group-commit.base.txt 1-group-commit.gc.txt
```

The files `curve` have a single run per rate, and are there for the shape only.
