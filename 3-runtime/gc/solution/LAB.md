# Answers: when does it run, and what does it cost?

The formula is **goal = live + (live + roots) × GOGC / 100**. **[documented]** The roots are the goroutine stacks and the global variables.

| Question | Answer | Why |
|---|---|---|
| goal, `GOGC=100` | 128 MiB | 64 + 64 × 1 |
| goal, `GOGC=50` | 96 MiB | 64 + 64 × 0.5 |
| goal with stacks | 160 MiB | 64 + (64 + 32) × 1. Before Go 1.18, the stacks did not count, and it was 128. |
| cycles with 64 MiB alive | about 16 | Between two collections, there is room for 64 MiB of new objects. 1024 / 64 = 16. |
| cycles with nothing alive | about 140 | The heap is at least 4 MiB × GOGC/100. **[documented]** So a program with a tiny heap collects *more* often than a large one. At most 256 are possible. Since some objects survive while a cycle runs, it is less. |
| cycles with `GOGC=off` | 0 | Nothing starts a collection. |
| cycles with a limit | about 15 | Now the limit decides. It covers all of the memory that the runtime has: its own tables, stacks, and pages that are free but not returned. About 70 MiB are left for new objects, and 1024 / 70 is about 15. |
| `[]*T` against `[]T` | 2 to 3 times | The bytes to look at are nearly the same. But each pointer leads to an object somewhere else, whose mark bit has to be found and set. The cost is in the *number of objects*. |
| no pointers | about 0% | The allocator knows for each object whether it has pointers. One without them is marked and never read. |

## The grid

Measured here, with 8 CPUs. The program does nothing but allocate, so the collector's share is far higher than in a real one. Your numbers differ, and the order does not:

```
GOGC  GOMEMLIMIT  collections  GC share of CPU  peak heap   time
50    none                 81              64%     86 MiB   1145 ms
100   none                 40              54%    113 MiB    866 ms
400   none                  9              27%    286 MiB    749 ms
50    100 MiB             123              66%     78 MiB   1543 ms
100   100 MiB             123              65%     78 MiB   1587 ms
400   100 MiB             123              66%     78 MiB   1595 ms
off   100 MiB             123              66%     78 MiB   1599 ms
50    65 MiB              597              71%     66 MiB   5519 ms
100   65 MiB              591              71%     66 MiB   5553 ms
400   65 MiB              598              71%     67 MiB   5503 ms
off   65 MiB              604              71%     66 MiB   5679 ms
```

- Every factor of two in `GOGC` halves the number of collections and costs memory. It is a trade, and not an optimisation.
- With a limit of 100 MiB, all four rows are the same. The limit asks for a collection before `GOGC` does, so `GOGC` has no effect any more. Whoever sets a limit close to the live heap has replaced one setting by the other.
- With a limit of 65 MiB for 50 MiB of live data, the collector runs 600 times, and the program takes six times as long. This is the beginning of a **death spiral**. The runtime stops at about half of the CPU time and rather exceeds the limit. **[documented]** The program does not die, but it becomes several times slower, and that is harder to notice than a crash.

## The fix

Three steps, and the second one is easily missed:

1. `map[uint64]*Item` has one object and one pointer for each player. With values in the map, the objects are gone.
2. The scan is still there, because `time.Time` contains a pointer to its location. The map would still be scanned as a whole, for nothing but pointers to `time.Local`.
3. Storing `UnixNano()` breaks the zero time, whose value does not fit into 64 bits. The documentation says that the result is undefined then. Seconds and nanoseconds separately have no such limit.

`/gc/scan/heap:bytes` counts an object only up to its last pointer. It is good for this gate, but it is **no measure of the cost**: `[]*T` can have fewer scannable bytes than `[]T` and still take longer. For the cost, look at `/cpu/classes/gc/total:cpu-seconds`.
