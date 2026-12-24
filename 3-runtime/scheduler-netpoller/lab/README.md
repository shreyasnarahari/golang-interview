# Lab: what waits, and who runs next?

**Predict.** Seven questions about threads, order and time.

```bash
make predict L=scheduler-netpoller
make measure L=scheduler-netpoller
```

**Look.** `go test -trace` and `go tool trace` show the scheduler at work. Record the program that you are about to repair, and look for the time between "runnable" and "running":

```bash
go test -run Load -trace /tmp/trace.out -o /tmp/docs.test ./3-runtime/scheduler-netpoller/fix
go tool trace /tmp/trace.out       # choose "Scheduler latency profile", then "View trace by proc"
```

`GODEBUG=schedtrace=100 go test -run Load ./3-runtime/scheduler-netpoller/fix` prints the length of the run queues ten times a second.

**Fix.** In [`../fix/`](../fix/), heavy requests ruin the latency of the cheap ones. Bring the 99th percentile down to a quarter.

```bash
make check L=scheduler-netpoller
```

The explanations are in [`../solution/LAB.md`](../solution/LAB.md).
