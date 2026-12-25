# Performance report of the reference

## Setup

- CPU: Intel Core i5-10300H, 8 logical CPUs. Linux 6.18 on WSL2, go1.27.5
- Data on ext4, on a virtual disk. A write of 150 bytes with `fsync` takes 1.8 ms there (p99 3.3 ms), so about 550 per second.
- Sync policy: every write is synced before it is answered (`-sync-every 0`), before and after.
- 64 connections, values of 100 bytes, 100,000 keys, only `SET`, unless something else is said.
- The versions took turns, sample by sample. Another program was using the machine from time to time. A sample was thrown away and repeated if other processes had more than 6% of the CPU time while it ran. The result of a sample played no part in that. The raw samples are in [`data/`](data/).

## Baseline

One lock, and one sync for each write.

| Rate asked | Writes/s | p50 | p99 |
|---|---|---|---|
| 100 | 100 | 2.9 ms | 5.8 ms |
| 200 | 200 | 2.7 ms | 5.7 ms |
| 400 | 400 | 2.5 ms | 3.8 ms |
| 550 | 550 | 2.5 ms | 10.3 ms |
| 600 | 590 | 51 ms | 78 ms |
| 800 | 604 | 344 ms | 647 ms |

**The limit is 590 writes per second** (±2%, 10 samples). Beyond it, the queue grows for as long as the load lasts, so the latencies there say how long the measurement was and nothing else.

## Improvement 1: writes share a sync

**Hypothesis,** written before the change: the limit is the number of syncs, and not the CPU. One sync takes 1.7 ms, and 1/1.7 ms is 590 per second, which is what was measured. If all writes that arrive during a sync share the next one, the limit should rise with the number of clients, up to 64 times.

**Evidence:** at the limit, the CPU was idle for more than 85% of the time. In the goroutine profile, 63 of 64 connections were waiting for the lock of the store.

**I would be wrong if** the throughput did not depend on the number of connections, or if the CPU was busy.

**Change:** one goroutine owns the log, takes all writes that are waiting, and syncs once (D12 in the [design log](../DESIGN.md)).

**Result:**

```
                                  │  base.txt  │                  gc.txt                  │
                                  │ commands/s │  commands/s   vs base                    │
Max/conns=64/pipeline=1             589.5 ± 2%   16467.0 ± 3%  +2693.38% (p=0.000 n=10)
Load/rate=400/conns=64/pipeline=1   400.0 ± 0%     400.0 ± 0%          ~ (p=1.000 n=10)

                                  │   p50-sec   │   p50-sec    vs base               │
Load/rate=400/conns=64/pipeline=1   2.283m ± 1%   2.336m ± 1%  +2.32% (p=0.000 n=10)

                                  │   p99-sec    │   p99-sec     vs base          │
Load/rate=400/conns=64/pipeline=1   3.424m ± 14%   3.506m ± 14%  ~ (p=0.481 n=10)
```

28 times the throughput at the limit, and the same p99 at the same rate.

**The gate** asks for twice the throughput at the same p99. For that, look for the highest rate at which the p99 stays below a budget. With 6.5 ms (10 samples each):

| | Highest rate | p99 there | And beyond |
|---|---|---|---|
| before | 550 per second | 4.6 ms ± 22% | 78 ms at 600 |
| after | 8,000 per second | 5.8 ms ± 10% | 94 ms at 12,000 |

That is 14.5 times as much. But the p99 is not *equal*: it is 25% higher, and between 1,000 and 8,000 per second it stays at 5.3 to 5.8 ms. The reason is in the design. A write that arrives during a sync waits for the end of that one, and then for its own. Whoever needs the 4 ms of an idle store has to stay below 500 per second, as before.

**What it costs:** a single client is 2% slower, because two goroutines have to be woken for each write: 571 against 558 writes per second (p = 0.014, n = 10). The p50 at a low rate is 2% higher for the same reason. I had expected no difference.

## Improvement 2: the writes of a pipeline share a sync

**Hypothesis:** a client that sends 16 commands at once still waits for 16 syncs, one after the other, because the connection executes one command at a time. If it starts all of them and then waits, a pipeline should cost about as much as a single command.

**Evidence:** with improvement 1, pipelines of 16 brought next to nothing: 4,715 against 4,091 commands per second in a first look on a busy machine. All goroutines waited in `Store.do`, called by `set`.

**I would be wrong if** the time was spent on reading and parsing commands. Then the CPU would be busy.

**Change:** `SetLater` starts a write, and the connection waits for all of them before it does anything else (D13).

**Result:**

```
                         │  base.txt  │                 gc.txt                 │                  pl.txt                  │
                         │ commands/s │  commands/s   vs base                  │  commands/s    vs base                   │
Max/conns=64/pipeline=16   621.5 ± 2%   17183.0 ± 4%  +2664.76% (p=0.000 n=10)   123433.0 ± 8%  +19760.50% (p=0.000 n=10)
```

With improvement 1 alone, a pipeline of 16 is no faster than single commands (17,183 against 16,467). With both, it is 7.2 times as fast. The hypothesis said 16 times. The rest is lost because the rounds take longer: 1,024 writes have to be read, encoded, applied and answered in each.

**What it costs:** a second method in the interface between the server and the store, and memory for the writes that are on their way.

## What did not work: waiting for company

**Hypothesis:** if the committer waits for half a millisecond before it syncs, more writes will gather, and each sync pays for more. PostgreSQL has a setting for that, `commit_delay`.

**Result:**

```
                                  │   gc.txt    │              delay.txt              │
Max/conns=64/pipeline=1             16.47k ± 3%   17.18k ± 2%   (commands/s)
Load/rate=400/conns=64, p50         2.336m ± 1%   4.435m ± 1%
Load/rate=400/conns=64, p99         3.506m ± 14%  6.714m ± 4%
```

4% more at the limit, and twice the latency everywhere else.

**Why not:** at the limit, it saves something and costs about the same. Without the pause, each round of the 64 clients takes two syncs: the first ones to come start a sync at once, and the others gather meanwhile and share the next. (64 clients and 16,467 writes per second are 3.9 ms per round. In the test with a simulated disk, 10 rounds took 16 syncs.) With the pause, one sync is enough, but the pause takes 1.1 ms, because a sleep of 0.5 ms takes that long on this machine. At a low rate, there is nothing to save: at 400 writes per second, the next one comes after 2.5 ms, so the pause is mostly in vain.

There, the p50 rose by 2.1 ms, and the pause explains only 1.1 of them. I do not know where the rest comes from.

## PGO

**Expected:** nothing for writes, because the store waits there. For reads from memory, where the CPU is the limit, 2 to 5%.

**Result,** with 80% `GET` in pipelines of 32, without a disk, and with a profile of that same load:

```
                         │  plain.txt  │              pgo.txt               │
                         │ commands/s  │ commands/s   vs base               │
Max/conns=64/pipeline=32   447.9k ± 2%   458.4k ± 2%       ~ (p=0.190 n=10)
```

**No difference that could be shown.** If there is one, it is smaller than about 4%. In the profile, a third of the time is system calls and the search in the tree, and the search consists of comparing strings and waiting for memory. The compiler can improve neither. So there is no `default.pgo` in this repository.

## What limits it now

- **Writes:** the disk, still. Each round of the 64 clients takes 3.9 ms, which is two syncs and the way to the clients and back. More clients help, because a sync takes the same time for more writes. At 12,000 per second, the p99 has risen to 94 ms, so that is the end of the useful range.
- **Reads:** 450,000 commands per second in pipelines. The tree takes 20% of the time in the profile, the garbage collector about as much, and the network most of the rest. A map instead of the tree would help the reads, and would cost the snapshots (D1).
- **What I would try next:** writing the log into space that was allocated before. Then a sync does not have to write the new length of the file as well.
