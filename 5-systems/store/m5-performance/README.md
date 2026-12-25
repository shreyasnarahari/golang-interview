# M5: make it fast, and prove it

Your store is correct and slow. Now you find out what limits it, move that limit, and show with numbers that you did. All checks of M1 to M4 have to pass afterwards, because the fastest log is one that nobody syncs.

You change your own `m1-core`, `m2-server` and `m3-durability` in place. Commit before you start.

## 1. A load generator: [`load/`](load/load.go)

```bash
make try U=m5-performance/load
```

It keeps to a timetable, whatever the store does, and measures from the moment at which a request was *due*. [`cmd/loadgen`](../cmd/loadgen/main.go) uses it.

## 2. A baseline

```bash
go build -o /tmp/stored-base ./5-systems/store/cmd/stored
go build -o /tmp/loadgen ./5-systems/store/cmd/loadgen
/tmp/stored-base -dir ~/store-bench -debug localhost:6060
/tmp/loadgen -rate 0                         # the limit
/tmp/loadgen -rate 100,200,400,600,800,1000  # the curve, up to the limit and past it
```

- **Look at the file system first.** On many systems, `/tmp` is in memory, and a sync there costs nothing. `df -T DIR` says what it is.
- **Keep the old binary.** You will need it again for a fair comparison.
- **Nothing else may run.** If you cannot avoid that, take the samples of both versions in turn, so that a disturbance hits both.

## 3. A hypothesis, then a change

Write down what you believe the limit is, *what you would see if you were wrong*, and what the change should gain. Then look at profiles and traces:

- An idle CPU at the limit means that something waits. The goroutine profile says where (`/debug/pprof/goroutine?debug=1`), and the CPU profile cannot.
- Calculate. If one write needs one sync, and the disk can do *n* syncs per second, you know the limit without a profile.

Make two improvements that the evidence supports. `throughput/` checks what the most obvious one has to do:

```bash
make try U=m5-performance/throughput
```

## 4. Proof

```bash
/tmp/loadgen -rate 0,400 -count 10 -bench > base.txt    # with the old server
/tmp/loadgen -rate 0,400 -count 10 -bench > new.txt     # with the new one
.bin/benchstat base.txt new.txt
```

Also try PGO: record a CPU profile under load, build with `-pgo=cpu.pprof`, and measure again. Say what you expected, and what happened.

## The gate

Fill in [`REPORT.md`](REPORT.md).

- At least twice the throughput of the baseline at the same p99, or the same throughput at half the p99. The same machine, the same sync policy.
- `benchstat` with at least 10 samples for each claim.
- One attempt that did *not* work, written up like the others.
- All checks of M1 to M4 pass with the new code: `make try U=5-systems/store` and `make store-crash MINE=1`.
