# The garbage collector: a price list

Go's collector finds everything that can still be reached, and frees the rest. It works at the same time as the program and moves nothing. Most programs need to know only this: **its cost per cycle depends on what lives, and the number of cycles depends on what you allocate.** There are two ways to pay less: allocate less, or give it more memory.

## A cycle

1. A short stop, to turn on the write barrier. All goroutines are paused, usually for some tens of microseconds.
2. **Marking**, while the program runs. Starting from the stacks and the globals, the collector follows every pointer. It uses a quarter of the CPUs for this. **[implementation, Go 1.27]**
3. Another short stop to finish.
4. **Sweeping**, bit by bit, when new memory is needed.

The stops are short and do not depend on the size of the heap. What you notice is the marking: a quarter of the CPU is gone, each write of a pointer is a little slower, and there are assists.

**Assists:** a goroutine that allocates during the marking has to help, in proportion to what it allocates. Otherwise the heap could grow faster than it is marked. So a request that allocates a lot becomes slower *exactly when* a cycle is running. In a CPU profile this is `runtime.gcAssistAlloc`, and in a trace it is shown as "MARK ASSIST". It is the most frequent reason for "the garbage collector makes my latency bad".

Since Go 1.26, marking works on small blocks of memory instead of single objects by default (*Green Tea*). **[documented]** Neighbouring objects are then scanned together, which uses the cache better. The rules in this text have not changed.

## When does it run?

The next cycle has to be finished when the heap reaches the goal:

> **goal = live + (live + roots) × GOGC / 100**

*Live* is what survived the last cycle, and *roots* are the goroutine stacks and the globals. **[documented]** With the default of 100, the heap grows to about twice the live heap, and at least to 4 MiB. In addition, the runtime starts a cycle if there has been none for two minutes.

This gives you the arithmetic: at 1 GiB of live data and 100 MiB of new objects per second, there is a cycle every ten seconds. With 200 MiB per second, every five.

## Two settings

**`GOGC`** trades memory for CPU time. Doubling it halves the number of cycles.

**`GOMEMLIMIT`** (since Go 1.19) is a soft limit for all memory of the runtime. When the total comes close to it, cycles start earlier than `GOGC` asks for. It does not include memory that C code allocates, and it cannot prevent an out-of-memory kill for certain. **[documented]** Two sensible uses:

- `GOGC=100` and a limit a bit below that of the container. In normal operation it does nothing, and in a peak it prevents the kill.
- `GOGC=off` and a limit. The collector runs only when the memory is really needed. Good if the process has the container for itself, and its live heap stays clearly below the limit.

If the live heap comes close to the limit, each cycle frees very little, and the next one starts at once. To avoid that the program does nothing else any more, the collector gives up the limit when it uses more than about 50% of the CPU. **[documented]** A limit that is too tight is worse than none.

A large dummy allocation to delay the cycles (*ballast*) is obsolete. Use the limit.

## What makes marking expensive?

The number of objects, and the number of pointers. Not the number of bytes: an array of a gigabyte without pointers is marked and never read. So for large, long-lived data:

- Values instead of pointers: `[]T` and `map[K]V`, not `[]*T` and `map[K]*V`.
- No hidden pointers. `string`, slices, maps, interfaces and **`time.Time`** contain them.
- An index into one large slice instead of a pointer.
- Really large caches: a few large byte arrays with offsets into them, or memory outside of the process.

Do not do this everywhere. It makes code harder to read, and pays off only where millions of objects live for a long time.

## Lifetimes are not your job, except when they are

"Memory leak" in Go means that something still refers to it: a global map that only grows, a small slice of a large array, a goroutine that never ends, a timer. The heap profile with `inuse_space` shows who allocated it. It does not show who holds on to it. For that, read the code with the type in mind.

For the few cases in which something has to happen when an object dies, there is `runtime.AddCleanup` (since Go 1.24). It says nothing about *when*, and at the end of the program it may not run at all. **[documented]** `Close` stays the way to release a file. `weak.Pointer` refers to an object without keeping it alive, which is useful for caches of things that somebody else owns.

## What you may rely on

**Guaranteed:**

- What can be reached is never freed.
- The two settings, their meaning, and the formula in the [GC guide](https://go.dev/doc/gc-guide).

**True today, but not promised:**

- The share of a quarter, the length of the stops, 4 MiB, two minutes.
- That objects do not move.

## Read next

- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide). It is the best text on the subject, with interactive graphs.
- [Go 1.26 release notes](https://go.dev/doc/go1.26#runtime) and [The Green Tea Garbage Collector](https://go.dev/blog/greenteagc)
