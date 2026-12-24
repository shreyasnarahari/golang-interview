# Topic 11 Labs: Scheduler Experiments

Hands-on experiments for the GMP scheduler. Run the commands from this directory
(`lab/`). Write down an answer to each question before you run anything. The
expected results are hidden for that reason.

---

## Lab 1: schedtrace — Watch the Run Queues Fill Up

`schedtrace/` spawns 4×`NumCPU` busy goroutines — more runnable goroutines
than there are **P**s — for 4 seconds.

**Predict.** With 8 **P**s and 32 goroutines that never block:

1. How many **P**s are idle?
2. How many goroutines wait in run queues, in total, at any moment?
3. How many OS threads does the runtime create: about 8, or about 32?

**Run.** Build first. With `go run`, the go command prints its own scheduler
traces into the same output.

```bash
go build -o /tmp/schedtrace ./schedtrace
GODEBUG=schedtrace=1000 /tmp/schedtrace
```

(`schedtrace=1000` prints a scheduler snapshot every 1000 ms.)

<details>
<summary>What to observe</summary>

```
SCHED 1002ms: gomaxprocs=8 idleprocs=0 threads=9 spinningthreads=0 needspinning=1 idlethreads=0 runqueue=17 [ 2 0 0 1 0 2 1 1 ] schedticks=[ 45 47 44 46 47 42 50 46 ]
```

| Column | Meaning |
|---|---|
| `SCHED 1002ms` | Time since program start. |
| `gomaxprocs=8` | Number of **P**s (logical processors). |
| `idleprocs=0` | **P**s with no work — 0 here because every **P** is saturated. |
| `threads=9` | Total **M**s (OS threads) the runtime has created. |
| `spinningthreads` | **M**s actively spinning, hunting for work to steal. |
| `idlethreads` | Parked **M**s with no **P** bound. |
| `runqueue=17` | Goroutines waiting in the **Global Run Queue**. |
| `[ 2 0 0 1 ... ]` | Per-**P** local `runq` lengths. |
| `schedticks=[ ... ]` | Per-**P** scheduler tick counts; every 61st tick forces a GRQ check. |

1. None.
2. 24: the 32 goroutines minus the 8 that are running. Here that is 17 in the
   global queue and 7 in the local ones.
3. About 8. A goroutine that is waiting for a **P** needs no thread.

The first line, at 0ms, describes the program before it has started its
goroutines.

</details>

---

## Lab 2: gomaxprocs — Scaling CPU-Bound Work

`gomaxprocs/` runs the same CPU-bound workload across `NumCPU` worker
goroutines twice: once with `runtime.GOMAXPROCS(1)` (one **P**, one core) and
once with `runtime.GOMAXPROCS(NumCPU)` (all cores).

**Predict.** On your machine, will the second run be `NumCPU` times faster? If
not, name two things that stand in the way.

**Run:**

```bash
go run ./gomaxprocs
```

<details>
<summary>What to observe</summary>

```
NumCPU=8, 8 workers x 200000000 iterations each
GOMAXPROCS=1:   1.410761201s
GOMAXPROCS=8: 329.435202ms
speedup: 4.28x on 8 cores
```

With one **P** the goroutines take turns; with `NumCPU` **P**s they run in
parallel. The speedup is below the core count mostly because of shared
hardware: two logical CPUs on one physical core share its execution units, and
cores clock lower when all of them are busy. Scheduling overhead plays a small
part. Try `GOMAXPROCS=2` and `GOMAXPROCS=4` by editing `measure(...)` to see the
scaling curve.

</details>

---

## Lab 3: preemption — Asynchronous Preemption Since Go 1.14

`preemption/` pins `GOMAXPROCS` to 1 and launches a goroutine running a tight
`for {}` loop with no function calls. `main` sleeps for 50ms and then prints how
long that really took.

**Predict.** There is one **P**, and the loop never gives it up. Does `main`
print anything? If so, after 50ms, or noticeably later?

**Run:**

```bash
go run ./preemption
```

<details>
<summary>What to observe</summary>

```
main resumed after 56ms despite a tight loop hogging the only P
```

The program terminates normally. In Go < 1.14 this exact program would hang
forever: the loop has no `morestack` preemption point, so with a single **P**
`main` could never resume after `time.Sleep`.

Since Go 1.14 the runtime sends the thread a `SIGURG` signal, which can pause a
goroutine at almost any instruction. `main` may still be a little late, because a
goroutine normally runs for about 10ms before it is preempted.

</details>
