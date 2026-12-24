# Experiment: does a profile make it faster?

With *profile-guided optimisation*, the compiler reads a CPU profile and treats the hot places differently: it inlines more there, and calls the most frequent type of an interface directly. Find out what that is worth for this program.

```bash
cd 4-engineering/profiling/pgo
go build -pgo=off -o /tmp/plain .
/tmp/plain -cpuprofile /tmp/cpu.pprof
go build -pgo=/tmp/cpu.pprof -o /tmp/guided .
for i in 1 2 3 4 5; do /tmp/plain; /tmp/guided; done
```

Before you run it, write down what you expect, in percent. Afterwards, write down what you measured, including the spread between the runs. **"No measurable difference" is a result.** `go build -pgo=/tmp/cpu.pprof -gcflags=-m=2 . 2>&1 | grep -i devirtualiz` shows what the compiler did.

What was measured for this text is in [`../solution/PGO.md`](../solution/PGO.md).
