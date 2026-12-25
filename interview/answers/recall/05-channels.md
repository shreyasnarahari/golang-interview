# Goroutines and channels: answers

### 05.01

An OS thread has a large fixed stack (typically 1–8 MB), is scheduled preemptively by the kernel, and context switches involve kernel trap and register/stack swapping. A goroutine starts with a tiny growable stack (at least 2 KB; since Go 1.19 the starting size adapts to the average stack in use **[implementation, Go 1.27]**), is multiplexed onto a small pool of OS threads by the Go runtime scheduler (GOMAXPROCS threads executing user code), and switches in user space — orders of magnitude cheaper. You can comfortably run hundreds of thousands of goroutines; that many OS threads would exhaust memory.

**Then ask:** What does GOMAXPROCS control? When does a goroutine block its underlying OS thread?

### 05.02

An unbuffered channel (`make(chan T)`) synchronizes sender and receiver: the send blocks until a receiver is ready and vice versa — a direct handoff (rendezvous). A buffered channel (`make(chan T, n)`) lets sends complete without a receiver until the buffer is full; receives block only when the buffer is empty. Both kinds order memory: a send happens before the receive of that value completes **[spec]**, so the receiver may read whatever the sender wrote earlier. An unbuffered channel gives an extra edge in the other direction: the receive happens before the send completes, so a finished send tells the sender that the value has arrived. With a buffer you give up that knowledge, not the ordering of the data.

**Then ask:** Does a buffered channel of capacity 1 behave like an unbuffered channel? Which one would you pick for a worker pool, and why?

### 05.03

| Operation | nil channel | open channel | closed channel |
|---|---|---|---|
| send | blocks forever | blocks until receiver/buffer room | **panics** |
| receive | blocks forever | blocks until value/close | drains buffer, then zero value + `ok=false` |
| close | **panics** | succeeds, wakes receivers | **panics** |

Key consequences: a nil channel in a `select` case is never ready — a feature used to disable a case dynamically (set the channel var to nil). Blocking forever on nil is a goroutine leak, not a panic, so it passes tests silently.

**Then ask:** Why is the "never-ready nil case" useful in `select`? What does `close(nil)` panic message say?

### 05.04

The choice is pseudo-random with uniform probability — the runtime (`selectgo`) shuffles the poll order before scanning. There is no priority among ready cases; source order does not matter. Only if *no* case is ready does `default` run (or the select blocks without one). If you need priority, structure it explicitly — e.g. do a non-blocking check of the high-priority channel first, then fall into a full `select`. If you need strict fairness, one common trick is to merge streams or drain in a loop rather than relying on select's random pick.

**Then ask:** How would you implement a priority channel pair? What does adding `default` change about blocking behavior?

### 05.05

`hchan` (src/runtime/chan.go) contains:
1. `qcount`: current number of items in the buffer.
2. `dataqsiz`: circular buffer capacity (0 for unbuffered).
3. `buf`: pointer to the circular array of elements.
4. `elemsize`/`elemtype`: element size and type, needed for `memmove` into slots.
5. `sendx` & `recvx`: send/receive index offsets into the circular buffer.
6. `recvq` & `sendq`: wait queues (`waitq` of `sudog` structs) of blocked receiver/sender goroutines.
7. `closed`: flag set by `close`.
8. `lock`: a single mutex protecting all of the above — channel ops are not lock-free.

For an unbuffered channel, send/receive is a direct handoff: the sender copies its value straight into the waiting receiver's `sudog` slot and wakes it, skipping `buf` entirely.

**Then ask:** How does `close(ch)` interact with `recvq`/`sendq`? Why does the runtime keep blocked goroutines in `sudog` wrappers instead of on a list of goroutines?

### 05.06

In `runtime.chansend`: acquire the channel's `hchan` lock; if the channel is closed, unlock and panic (`send on closed channel`). Then check `recvq`: since a receiver is waiting, dequeue its `sudog` and copy `v` *directly into the receiver's variable* via typed memory move (`sendDirect`) — the value never touches `buf`. The receiver's `sudog` is completed and the goroutine is made runnable (`goready`); the sender continues immediately without blocking. Contrast with no receiver waiting: the sender parks itself by allocating a `sudog`, enqueuing on `sendq`, and calling `gopark` — and this is why an unbuffered receive *observing* the value establishes a happens-before edge with the send, per the memory model.

**Then ask:** How does the buffered case differ when `buf` has room? Where does `select` fit — what is `selectgo` doing with multiple `sudog`s?

### 05.07

Each leaked goroutine holds at least its stack (from 2 KB up to whatever it grew to) plus everything reachable from its frames — a leaked handler goroutine can pin request buffers, so 100k leaked goroutines can mean gigabytes. Symptoms: monotonically rising `runtime.NumGoroutine()`, RSS growth, and eventually GC pressure even at steady request rates. Hunt procedure: (1) hit `/debug/pprof/goroutine?debug=1` (or `pprof.Lookup("goroutine").WriteTo(w, 2)`) twice, minutes apart, and diff — leaked goroutines cluster at identical stack sites with growing ages (`goroutine ... [chan receive, 9 minutes]`). (2) Trace the stack to the missing close/cancel. Common culprits: sends/receives with no `ctx.Done()` escape, unclosed response bodies spawning read loops, and workers ranging over a channel nobody closes. (`time.Tick` used to be on this list. Since Go 1.23 the garbage collector frees a ticker that nothing refers to. **[documented]**) In tests, `go.uber.org/goleak` snapshots goroutines before/after and fails on survivors.

**Then ask:** Why do leaked goroutines show a duration in the profile? What does the `goroutine profile: total N` header tell you versus active count?
