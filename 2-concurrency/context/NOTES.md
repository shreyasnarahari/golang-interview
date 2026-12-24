# Context: who gave up, and who needs to know

A context carries two things down the call tree: **a signal to stop**, and a few values that belong to the request. It carries nothing up. A function that receives one promises to return soon after it ends.

## The rules

- Pass it as the first parameter. Do not keep it in a struct, because a struct outlives a request.
- Whoever derives a context calls its `cancel`, usually with `defer`. Without that, the child stays registered with its parent until the parent ends. **[documented]** `go vet` finds many cases (`lostcancel`).
- Cancellation goes down and never up. A child can end earlier than its parent, not later. A longer timeout below a short one has no effect.
- It is **cooperative**. Nothing is interrupted. A loop that never looks at `ctx.Done()` runs to its end.

## Who gave up?

`ctx.Err()` has only two values, `Canceled` and `DeadlineExceeded`. That is too little to act on. Did the client hang up? Then log nothing and send nothing. Did our own limit for the database apply? Then count it and perhaps try again. Did the whole request run out of time? Then stop.

`context.Cause` (Go 1.20, with timeouts since 1.21) answers the question. Give every limit its own error:

```go
ctx, cancel := context.WithTimeoutCause(ctx, 2*time.Second, ErrDatabaseSlow)
defer cancel()
```

The first event decides, and the cause does not change afterwards. **[documented]** Two traps remain:

- Libraries return `ctx.Err()`, not the cause. Translate it at the place where the context was created, because only there is it clear what it means.
- An error is not a timeout just because the deadline has passed by now. Check that the *error* is the context's error before you replace it.

## Layers of time limits

A robust call has three: an **attempt** timeout for a single try, an **overall** deadline for all tries together with the pauses, and the **caller's** context above both. If you have only one, then either one hanging attempt uses up everything, or the retries go on for ever.

Every step of the loop has to obey the context: the request, waiting for a free place, and the pause. A plain `time.Sleep(backoff)` is the usual mistake. It makes a shutdown wait for the longest pause.

## Retries

- Repeat only what can succeed next time. "Not found" will not, and a write may have happened although the answer was lost. Repeat writes only if they are idempotent.
- Let the pause grow, with an upper limit. `base << n` overflows at some point. A negative duration means no pause at all, which is the opposite of what you want.
- Add **jitter**. A thousand clients that failed at the same moment otherwise come back at the same moment. A random pause between zero and the limit spreads them best.
- Do not hold on to a connection or a place in a semaphore during the pause.
- Limit the retries in the whole system. Three layers with three attempts each turn one request into 27.

## Work that has to go on

Some work must not end with the request: an audit record, a cache fill that others wait for. Passing the request's context loses it when the client hangs up. `context.Background()` loses the trace ID. `context.WithoutCancel(ctx)` (Go 1.21) keeps the values and drops the cancellation *and the deadline*. **[documented]** So give it a new deadline straight away, and an owner that waits for it at shutdown.

In `net/http`, the request's context ends when the client's connection closes, when the request is cancelled in HTTP/2, **or when the handler returns.** **[documented]** A goroutine that a handler leaves behind with `r.Context()` is cancelled almost at once.

## Bridging to code without a context

`context.AfterFunc(ctx, f)` (Go 1.21) runs `f` on a goroutine of its own when the context ends. It connects a context to anything that can be woken up in another way: set a deadline on a connection, close a file, call `Broadcast` on a `sync.Cond`. Its `stop` returns false if `f` has been started, and does **not** wait for it. **[documented]** If `f` changes something that you want to reset, wait for `f` yourself.

## Values

Use them for data that belongs to the request and passes through code that does not care: a request ID, a trace, an authenticated user. Do not use them for optional parameters, a logger that the function needs, or a database handle. The type system cannot check them, and a missing value shows up only at run time. The key has to be a type of your own that is not exported, so that two packages cannot collide.

## What you may rely on

**Guaranteed:**

- `Done` is closed no later than all calls after the first `cancel` return, and the cause is fixed from then on.
- A derived context ends when its parent ends.
- Everything written before `cancel` is visible after a receive from `Done`.

**True today, but not promised:**

- The order in which several `AfterFunc` functions run.
- How long a timer takes beyond its deadline.

## Read next

- [`context`](https://pkg.go.dev/context), including the examples of `AfterFunc`
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Exponential Backoff And Jitter](https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/)
