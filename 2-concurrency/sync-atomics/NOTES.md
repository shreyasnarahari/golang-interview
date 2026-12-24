# Locks and atomics: protect the invariant, not the variable

A data race is easy to fix: put a lock around each access, and `-race` is silent. The program can still be wrong. What needs protection is a statement about the state that has to be true whenever somebody else looks. "The cache has at most 100 entries." "A key is loading, or loaded, or neither." If you check it in one critical section and act on it in another, it may be false by then.

So write the invariant next to the mutex, and keep a critical section around the whole step from one valid state to the next.

```go
// mu protects the invariant that a key is never in both maps.
mu      sync.Mutex
entries map[K]*entry
calls   map[K]*call
```

## Three ways to get check-then-act wrong

- **Two critical sections.** `if !c.Has(k) { c.Set(k, load()) }` with a lock inside each method. Both callers see "no". Offer the whole operation as one method.
- **A read lock for a write.** With `RLock`, several goroutines are inside. Even `m[k]++` on an existing key is a write.
- **Load, then store, on an atomic.** `n.Store(n.Load() + 1)` loses updates, although each half is atomic. Use `Add`, or a `CompareAndSwap` loop.

## Never call unknown code under a lock

A callback, an interface method, a send to a channel, a network call: each one can take any amount of time, or come back and ask for the same lock. Go's mutexes are not reentrant. A goroutine that locks a `sync.Mutex` twice waits for itself for ever. **[documented]** Copy what you need, unlock, then call.

With `sync.RWMutex`, the trap is quieter. Two read locks in one goroutine usually work. But if a writer calls `Lock` between them, the second `RLock` waits for the writer, and the writer waits for the first `RLock`. **[documented]** A waiting writer blocks new readers, so that readers cannot starve it. That is a deadlock which no test shows until there is a writer at the wrong moment.

## Choosing a primitive

| You need | Use |
|---|---|
| an invariant over several fields | `sync.Mutex` |
| one number or flag that stands alone | `atomic.Int64`, `atomic.Bool` |
| a value that many read and few replace | `atomic.Pointer` to something that never changes |
| something that happens once and cannot fail | `sync.Once`, `sync.OnceValue` |
| to wait until several goroutines are done | `sync.WaitGroup` |
| to pass something on | a channel |

Start with a `Mutex`. An uncontended one costs some ten to twenty nanoseconds, and a contended one is a design question before it is a question of the primitive. An `RWMutex` has more bookkeeping, and all readers write to the same counter. It pays off if the read sections are long and writes are rare. Measure before you switch.

## Copy on write

`atomic.Pointer` with a value that is never modified is the best tool for configuration. Readers load the pointer once and work with a consistent snapshot. A writer copies, changes the copy, and swaps the pointer. The rule that makes it work: **after publication, nobody writes to the value.** Load once per operation. Two loads can return two versions.

With more than one writer, load and store must be one step. Use `CompareAndSwap` in a loop, or a mutex among the writers.

## Once is not enough

`sync.Once` runs its function once, even if it panics. `OnceValue` panics again with the same value on each call. **[documented]** Neither one tries again. For something that can fail, such as a connection, a failed first attempt would last until the restart. A mutex and a flag are enough, and they allow a retry.

## One load for many callers

When a popular entry expires, a hundred requests miss at the same time and all go to the database. The repair is to let the first one load and the others wait for its result (`singleflight`). Four details decide whether it works in production:

1. The value has to go into the cache *in the same critical section* in which the call is removed. Otherwise a caller in between finds neither.
2. The load must not end with the context of the first caller. The others did nothing wrong. `context.WithoutCancel` keeps the values and drops the cancellation. Give the load a deadline of its own.
3. Each caller waits with its own context.
4. A panic in the load must release everybody.

## sync.Map

`sync.Map` is not a faster map. Its documentation names two cases in which it reduces contention: a key is written once and read many times, as in a cache that only grows, or goroutines work on disjoint sets of keys. **[documented]** Otherwise use a map with a mutex. It has static types, and it lets you protect an invariant that covers the map *and* something else. `sync.Map` cannot do that: `LoadOrStore` is atomic, but a sequence of calls is not. `LoadOrStore(k, compute())` also evaluates `compute()` every time.

## Copying

A mutex must not be copied after its first use. **[documented]** The copy has the same state and protects nothing. `go vet` finds many cases (`copylocks`). That is why types with a mutex have pointer receivers.

## What you may rely on

**Guaranteed:**

- An `Unlock` is ordered before the next `Lock` that succeeds, so everything written in one critical section is visible in the next.
- Atomic operations behave as if they were executed in one sequentially consistent order.
- A blocked `Lock` on an `RWMutex` keeps out new readers.

**True today, but not promised:**

- The fairness of `Mutex`: a waiter that has waited for more than 1 ms gets the lock directly. **[implementation, Go 1.27]**
- Any number of nanoseconds.

## Read next

- [`sync`](https://pkg.go.dev/sync) and [`sync/atomic`](https://pkg.go.dev/sync/atomic): read the type comments in full
- [`singleflight`](https://pkg.go.dev/golang.org/x/sync/singleflight)
