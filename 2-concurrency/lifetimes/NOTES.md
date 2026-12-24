# Lifetimes: every goroutine has an owner

Starting a goroutine takes two letters. The work is in its end. Before you write `go`, answer three questions:

1. **Who owns it?** Some function or value is responsible for it.
2. **What makes it stop?** It finishes by itself, or it is told to.
3. **How does the owner know that it has stopped?**

If one of them has no answer, the program has a leak, or a race with a goroutine that is still running after "shutdown".

## What makes a goroutine leak

A goroutine ends when its function returns. **[spec]** Nothing else ends it: there is no way to stop one from outside. When a parent function returns, its goroutines go on. When `main` returns, the program exits and does not wait for them. **[spec]**

The garbage collector does not free a blocked goroutine, not even if nothing can ever wake it. **[implementation, Go 1.27]** Its stack stays, and so does everything that the stack refers to. The usual cases:

- A send to a channel whose receiver has gone away. This is the classic early return.
- A receive from a channel that nobody closes.
- A loop around a ticker with no way out.
- A call without a timeout to something outside of the process.

## Structured concurrency

The simplest discipline: **a function that starts goroutines waits for them before it returns.** Then goroutines nest in the same way as function calls. When the call has returned, nothing of it is left, and its errors have somewhere to go.

```go
func Sum(ctx context.Context, ...) (int, error) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait() // second: wait
	defer cancel()  // first: tell them to stop
	...
}
```

Deferred calls run in reverse order, so the cancellation comes first. The other way round is a deadlock.

A goroutine that outlives the function needs a longer-lived owner: a value with a `Close` or `Shutdown` method that signals *and waits*. A `Close` that only signals leaves a gap in which the goroutine still uses a file that the caller has just closed.

`WaitGroup.Go` (since Go 1.25) calls `Add` and `Done` for you. With the old form, the classic mistake is to call `wg.Add(1)` inside the new goroutine, where `Wait` can run before it.

## Common shapes

- **Generator:** a function returns a channel and starts the goroutine that fills and closes it. If the consumer may stop early, the generator needs a context. Often an iterator (`iter.Seq`) is better, because it needs no goroutine.
- **Fan-out:** several workers receive from one channel. The sender closes it, and that ends all of them.
- **Fan-in:** several goroutines send to one channel. No single sender may close it. Wait for all of them, then close it once.
- **First one wins:** start several, take one result, cancel the rest. Give the result channel one slot for each sender, so that a late one can deliver its result and end.

A pipeline is a chain of these. For each send in it, ask: what if nobody receives any more? The send has to be in a `select` with the context, or have a buffer that is large enough for certain.

## Errors and panics

A goroutine cannot return an error to anybody. Its owner has to provide the place. A small group type (this unit's build, or `golang.org/x/sync/errgroup`) does three things: it keeps the first error, it cancels the others, and it waits.

A panic that is not recovered ends the *whole process*, whichever goroutine it occurs on. **[spec]** `recover` works only in a function deferred by the same goroutine, so a `recover` in `main` or in an HTTP server does not protect against a goroutine that you started yourself. `net/http` recovers the panics of a handler, but not those of goroutines that the handler started. Hand the panic to the owner and let it continue there. It keeps its value, but the stack that it prints is the owner's, so record `debug.Stack()` if you need the original one.

There is a third way to end: `runtime.Goexit` runs the deferred calls and ends the goroutine, and `recover` returns nil. **[documented]** `t.FailNow` uses it. Code that signals its end in a `defer` handles all three. Code that signals after the call handles only the first.

## Limits

A goroutine is cheap, but what it uses may not be: connections, memory, a remote service's patience. When the number of tasks comes from outside, limit how many run at once. A buffered channel makes a good semaphore: send to take a slot, receive to return it. Return it in a `defer`. Otherwise the first error or panic loses a slot for good, and the program stops some time later, in an unrelated place.

## Finding leaks

- **In tests:** a `synctest` bubble fails if a goroutine is still blocked when it ends.
- **In production:** the `goroutineleak` profile (generally available since Go 1.27) lists goroutines that are blocked on something unreachable. It asks the garbage collector, so there are no false alarms. It misses goroutines that are blocked on something reachable, such as a global channel. **[documented]**
- **Over time:** export `runtime.NumGoroutine()` or `/sched/goroutines:goroutines`. A line that only goes up is a leak.

## What you may rely on

**Guaranteed:**

- Deferred calls run on a return, a panic and `runtime.Goexit`.
- The return of `Wait` is ordered after everything that the goroutines did before `Done`.
- An unrecovered panic ends the process.

**True today, but not promised:**

- Blocked goroutines are never collected.
- A new goroutine costs a few kilobytes.

## Read next

- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [`errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup), whose API the build follows
- [Notes on structured concurrency](https://vorpus.org/blog/notes-on-structured-concurrency-or-go-statement-considered-harmful/) by Nathaniel J. Smith
