# Answers: three sick services

| Service | Problem | What shows it |
|---|---|---|
| a | lock contention | The **mutex** profile names `(*Service).Sign`. Use `-cum`, because the time itself is booked on `Mutex.Unlock`. The CPU profile shows `sha256`, which is what the service is for, and only one CPU is busy. In the trace, one goroutine runs at a time, and all others wait. |
| b | goroutine leak | The **goroutine** profile has thousands of goroutines with one stack: `Wait.func1`, blocked in `chan receive`. |
| c | allocation and GC assists | The **allocs** profile, by `alloc_space`, names `Export`, `Sprintf`, `Join` and `append`. In the CPU profile with `-cum`, `runtime.mallocgc` has about a quarter of the time, and `runtime.gcBgMarkWorker` comes on top of that. In the trace, one collection follows the other. |

**The tool that finds nothing:** the `goroutineleak` profile lists 0 goroutines of service b. It reports only those that are blocked on something that nobody can reach any more. Here, the service still has every channel in its list `subs`, so as far as the runtime knows, a value could still come. From the point of view of memory, it is a leak of the *list*, which keeps the goroutines waiting. The ordinary goroutine profile makes no such distinction, and shows them.

**The heap profile** is misleading for service c. `inuse_space` shows the cache, which is fine, and hardly any of the garbage, because that is gone when the profile is taken.

## The repairs

- **a:** The signature is computed while the lock is held. Only the two maps need it. The key is a slice that never changes after it has been stored, so it can be used outside.
- **b:** Each call of `Wait` puts a channel into a list and never takes it out. It also starts a goroutine that ends only if a price for its product comes. The repair removes both: a client registers for one product, and leaves in every case. The map of maps keeps `Publish` fast.
- **c:** The whole export is built in memory four times over: as single lines, as a slice of lines, as one string, and as bytes. A buffered writer needs 4 KiB, whatever the number of orders is. The first line also reaches the client earlier.
