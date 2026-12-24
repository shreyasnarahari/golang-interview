# Diagnosis

## Root cause

Each failed request gets a goroutine that sleeps and then sends to the queue. Neither step looks at the context. After the shutdown, the workers no longer receive. The queue holds 100 requests, so the retries fill it up, and all further ones block in the send for ever. `Enqueue` has the same flaw for its other callers.

The outage matters because it makes every request fail. In normal operation, only a few retries are pending at a shutdown. They fit into the queue, and nobody notices that they are lost there.

## Evidence

- `show` reports about 200 goroutines too many right after the shutdown. Half a second later, about 100 are left, and that number no longer changes. The difference is the capacity of the queue.
- In the `goroutine` profile, the remaining ones share one stack: `Enqueue`, called from `process.func1`, in `chan send`.
- With a queue of 300 instead of 100, nothing is left behind. The leak depends on the queue being full, so the blocked operation is the send.

## Why this fix is enough

The goroutine of a retry can block in two places, the wait and the send. Both are now in a `select` with `ctx.Done()`, and so is every other call of `Enqueue`. The context ends exactly when the workers stop receiving. Until then, a retry still waits for as long as it takes, so none is lost.

Sending from the worker itself, without a goroutine, would also remove the leak. But if the queue is full, all workers would wait for a worker to make room, and the controller would stand still.
