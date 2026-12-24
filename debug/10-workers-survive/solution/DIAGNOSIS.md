# Diagnosis

## Root cause

There are two ways to end, and only one of them closes the queue.

1. **Cancellation:** when the context ends, a worker runs `for job := range p.jobs`. Such a loop ends when the channel is *closed*, not when it is empty. The comment says "what is left in the queue", but the worker waits for new jobs for ever. Only `Stop` closes the channel.
2. **Stop:** `close` has no protection against a `Submit` at the same time or later, and a send to a closed channel panics. The `default` case does not prevent that. A second call of `Stop` panics as well.

Beyond that, a pool whose context has ended still accepts jobs.

## Evidence

- In `show`, all 3 workers are still there half a second after the end of the context, although the queue is empty.
- The goroutine profile shows them in `chan receive`, in the inner loop.
- The panic says `send on closed channel` and names `Submit`.

## Why this fix is enough

Both ways now lead through `end`, which closes the queue exactly once. For the workers, there is only one signal left: the channel is closed. `range` delivers what is still queued first, and then ends the loop. That is the promise about accepted jobs.

A send and the close cannot meet, because both happen under the mutex, and `Submit` looks at `ended` under the same lock. This works because `Submit` never waits. If it did, it would hold the lock while it waits, and that is program 01.
