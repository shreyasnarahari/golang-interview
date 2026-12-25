# Package sync: answers

### 06.01

A `sync.Mutex` allows exactly one holder at a time. A `sync.RWMutex` allows many concurrent readers (`RLock`/`RUnlock`) but a writer (`Lock`/`Unlock`) excludes everyone. Choose `RWMutex` when reads vastly outnumber writes and critical sections are long enough to matter; for short critical sections or write-heavy workloads a plain `Mutex` is usually faster because `RWMutex` has extra bookkeeping (an atomic reader count plus writer coordination) and readers still contend on that shared counter.

**Then ask:** Can a goroutine upgrade an `RLock` to a `Lock` in Go? What is the zero value of both types?

### 06.02

**Normal mode**: blocked waiters join a FIFO queue, but when the lock is released, a *newly arriving* goroutine competes directly with the head of the queue — and usually wins because it is already running on a CPU while the queued waiter still has to be woken. This maximizes throughput but can starve queued waiters. **Starvation mode**: if a waiter has been queued for more than 1 ms (`starvationThresholdNs` in the runtime), the mutex switches to starvation mode: `Unlock` hands ownership directly to the front of the queue and new arrivals must queue even if the lock appears free. This bounds tail latency. The mutex leaves starvation mode when a waiter is the last in the queue or its wait was under 1 ms. Bottom line: normal mode favors throughput, starvation mode bounds tail latency.

**Then ask:** Why does letting newcomers barge in improve throughput? Does `sync.RWMutex` have the same two modes?

### 06.03

It races with `wg.Wait()`: the parent may reach `Wait` before the child goroutine ever gets scheduled and calls `Add`, so `Wait` sees a zero counter and returns immediately — the parent proceeds (or exits) while children are still running. It can also trigger the runtime panic "sync: WaitGroup is reused before previous Wait has returned" on repeated runs.
```go
// BUG: Wait can return before Add executes.
go func() {
    wg.Add(1) // too late
    defer wg.Done()
    work()
}()

// Correct: counter incremented before the goroutine starts.
wg.Add(1)
go func() {
    defer wg.Done()
    work()
}()
```
The memory model only guarantees ordering from `Add` to `Wait` when `Add` happens (or is sequenced) before the goroutine launch.

**Then ask:** How would the race detector catch this? How does `wg.Go` (Go 1.25) eliminate this class of bug?

### 06.04

With plain `Once.Do`, a panic **counts as done** — `Do` defers marking the `Once` complete before running `f`, so subsequent calls to `Do` return immediately without retrying, even though initialization failed (and the panic still propagates to the caller). This is a common footgun for fallible initialization. The Go 1.21 wrappers `sync.OnceFunc` / `OnceValue` / `OnceValues` do not retry either, but they do not hide the failure: if `f` panics, **every** call to the wrapped function panics with the same value **[documented]**. For setup that can fail, `OnceValues` returning `(T, error)` reports the error to every caller, but it remembers that error forever. If you need a retry, build it yourself with a mutex and a "done" flag that is set only on success.

**Then ask:** How would you implement retryable one-time initialization? Is `sync.Once` safe to use concurrently from many goroutines on the first call?

### 06.05

`Wait` must be called with `c.L` held; it atomically unlocks, suspends, and re-locks before returning. The predicate is checked in a `for` loop because waking up does **not** guarantee the condition still holds — another goroutine may have consumed the resource between `Signal` and your `Wait` returning, or `Broadcast` may wake more waiters than can proceed.
```go
c.L.Lock()
for !ready() {
    c.Wait()
}
// ... consume; condition guaranteed held here ...
c.L.Unlock()
```
Use `Signal` when exactly one waiter can make progress (e.g., one item added to a queue); use `Broadcast` when the state change may unblock many waiters (e.g., shutdown flag flipped, configuration reloaded). In modern Go, channels, `context`, or a plain mutex around a counter often express the same logic more clearly — `Cond` is mostly for low-level library code.

**Then ask:** Why must the lock be held when calling `Signal`/`Broadcast` in practice, even though the docs do not strictly require it? What happens if you call `Wait` without holding the lock?

### 06.06

The answer depends on the Go version — a strong candidate names both designs.

**Since Go 1.24**, `sync.Map` is a thin wrapper over `internal/sync.HashTrieMap`: a lock-free concurrent hash trie. Keys are hashed and placed in a tree of nodes; loads walk the trie using only atomic pointer loads (no locks at all), while stores rebuild only the small path from the root to the affected node using compare-and-swap (copy-on-write), so readers never block and writers only conflict on the same trie path.

**Before Go 1.24** (the classic interview answer), `sync.Map` used two maps: an immutable `read` map accessed locklessly via atomic loads, and a mutex-protected `dirty` map holding new entries. A read missing from `read` fell back to `dirty` under the mutex and incremented a `misses` counter; once `misses >= len(dirty)`, `dirty` was *promoted* to become the new `read`, amortizing lock cost. Deletes of keys in `read` were just an atomic CAS on the entry pointer using an `expunged` sentinel — no map mutation.

Either way, the design goal is the same: make reads of existing keys lock-free, which is why `sync.Map` wins for write-once/read-many caches and disjoint key sets, and loses to `RWMutex + map[K]V` for write-heavy or churning workloads.

**Then ask:** Why does the classic read/dirty design degrade when keys churn? What did Go 1.24's hash trie gain besides removing the mutex from reads?

### 06.07

Internally an `RWMutex` keeps an atomic reader count plus a writer semaphore. `RLock` increments the count; a writer calling `Lock` makes the count **negative** (subtracting `rwmutexMaxReaders`), so every *subsequent* `RLock` sees the negative count and queues behind the pending writer — a pending writer blocks new readers. The writer then waits until the readers that were already inside drain (`RUnlock` wakes the writer when the count returns to the negative floor), and the writer's `Unlock` wakes all queued readers. So a writer waits at most for the current generation of readers, never indefinitely.

The deadlock: if goroutine A holds `RLock` and calls `RLock` again (directly or via a helper), and a writer arrives between the two read-locks, the second `RLock` blocks behind the writer, while the writer waits for A's first `RLock` to be released — a cycle. Go forbids "upgrading" reads to writes for the same reason; recursive read-locking is only safe if no writer can ever arrive between the two acquisitions (in practice: never rely on it).

**Then ask:** Why is a plain `Mutex` often faster than `RWMutex` even in read-heavy workloads? How would you detect this deadlock in production?

### 06.08

`sync.Pool` keeps a per-P (per-logical-processor) private pool plus a per-P shared slice that other P's may steal from, so the common `Get`/`Put` path on the local P takes no lock at all. To survive GC without pinning memory, each P also keeps a **victim cache**: at every GC, the primary pool is demoted to "victim" and the previous victim cache is dropped entirely. A `Get` that misses the primary pool tries the victim cache before allocating fresh. Net effect: pooled objects survive at most roughly one GC cycle, and the pool is emptied at GC time — that is why the docs say any item may be removed automatically without notice. Consequences: use `Pool` for reusable scratch memory (buffers, temporary structs) to reduce allocation pressure, never for things whose lifetime matters (connections, sessions), and always reset state before `Put` to avoid leaking data between users.

**Then ask:** Why does per-P storage scale better than a single mutex-protected freelist? What kind of workload actually gets slower with `sync.Pool`?

### 06.09

The convention: the **sender closes the channel**, never the receiver, and when there are multiple senders (fan-in), none of them close it directly — a dedicated closer waits on a `sync.WaitGroup` and closes once all senders are done:
```go
var wg sync.WaitGroup
for _, in := range inputs {
    wg.Add(1)
    go func(ch <-chan int) {
        defer wg.Done()
        for v := range ch {
            out <- v // blocks forever if consumer is gone
        }
    }(in)
}
go func() { wg.Wait(); close(out) }()
```
Failure modes: a producer that sends on a closed channel panics; a consumer that ranges over a channel nobody closes blocks forever; and the fan-in goroutine above leaks if `out` has no reader — every stage must also respect cancellation (`select { case out <- v: case <-ctx.Done(): return }`) so a downstream exit propagates upstream instead of stranding goroutines. Rule of thumb: every goroutine needs a guaranteed path to exit, and channel close signals "no more values" downstream while `context.Context` signals "stop working" upstream.

**Then ask:** Why not just close every input channel from the receiver when it is done reading? How does this change if stages must preserve ordering?

### 06.10

Go copies the mutex struct — including its internal state (the locked flag and waiter count). The function now locks and unlocks an independent copy, so mutual exclusion is silently broken: two goroutines can be "inside the lock" simultaneously, producing data races that corrupt shared state. The same applies to copying any struct that embeds a `Mutex`, `RWMutex`, `WaitGroup`, or `Cond` after first use. Detection: `go vet` flags passing lock values by copy ("passes lock by value"), the `go test -race` race detector surfaces the resulting races at runtime, and the standard library embeds a `noCopy` sentinel in these types so linters can catch it. Fix: always pass pointers, and make the mutex an unexported field of the struct it protects.

**Then ask:** Why is copying a mutex that has never been used still risky? Where in the standard library is intentional mutex copying allowed (hint: before first use)?

### 06.11

`sync.Map` is specialized, not a drop-in replacement. It wins in two cases: **(1) write-once/read-many** — a key is stored once and read many times (e.g., a growing cache of service descriptors), because reads are lock-free; and **(2) disjoint key sets** — many goroutines each updating their own keys, avoiding contention on one big lock. It loses for general read/write workloads: keys/values are boxed into `any` (allocations, lost type safety, `interface{}` casts at call sites), Range is not a snapshot, and churning keys defeat its read-path optimizations. For everything else, `RWMutex + map[K]V` is typed and easier to reason about, and invariants across several keys are possible at all. For many writers, there are sharded maps with a lock per shard. Which one is the fastest depends on the workload. Since Go 1.24 `sync.Map` is backed by a lock-free hash trie, which improved write-heavy cases, but the API-level costs remain: erased types, and still no cheap way to count entries (no `Len` — you must `Range`). So answer with a benchmark of the actual workload.

**Then ask:** How would you shard a map to reduce lock contention, and what hash would you shard on? What does `sync.Map.Range` guarantee about consistency?
