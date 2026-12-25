# Waiting for a change: answers

The code is in [`watch.go`](watch.go).

**What they look at:** the channel that is closed and replaced. Closing a channel is a broadcast that works in a `select`, next to a context. `sync.Cond` cannot do that, except with an additional goroutine or `context.AfterFunc` for each waiter.

**The usual mistakes:** the version is checked, the lock released, and the channel read afterwards: a change in between is lost, and the waiter sleeps until the next one, which may never come. A channel with room for one wakes only one of a hundred.

## The three questions

1. Each change wakes all of them, and they take the lock one after the other: ten million wakeups per second. But a waiter that is still running when the next change comes does not miss anything, because it reads the current value. If the lock hurts, put value, version and channel into one struct, and swap an atomic pointer to it.
2. Not for a state: only the present counts, and that is why nobody has to be waited for. If each change matters, such as "100 euros less", you need a log and not a state. Then each reader has a position, and somebody has to decide how long old entries are kept.
3. `for s.version < min && ctx.Err() == nil { c.Wait() }`, and before that `stop := context.AfterFunc(ctx, func() { s.mu.Lock(); defer s.mu.Unlock(); c.Broadcast() })`. The end of any context wakes all waiters. It is right, and it is harder to see that it is.
