# Diagnosis

## Root cause

`Sum` stops receiving when it finds an error, but its goroutines do not learn about it. Both channels are unbuffered. Every worker that has a result waits in `results <- …`, and the producer waits in `todo <- i`. Nobody will ever receive from either channel again, so these goroutines stay blocked for the life of the process, together with `lines` and everything else that they refer to. An ending `ctx` has the same effect.

## Evidence

- `show` prints 500 more goroutines after 100 bad uploads: 4 workers and 1 producer for each. Good uploads leave nothing behind.
- The `goroutineleak` profile lists two stacks. One is blocked in `chan send` in `Sum.func2` (the workers), the other in `Sum.func1` (the producer). This profile reports only goroutines that the garbage collector can prove to be blocked for ever, because nothing else can reach the channel.
- The ordinary `goroutine` profile shows the same stacks, mixed with all the healthy goroutines.

## Why this fix is enough

There are exactly two places where a goroutine of `Sum` can block, and both now also wait for the context. `defer cancel()` ends that context on every way out: an error, the caller's cancellation, a normal return and a panic. `defer wg.Wait()` then makes `Sum` the owner of its goroutines, because it cannot return before they have ended.

A buffer of `len(lines)` would also stop the leak. But the workers would go on parsing a large file that has already been rejected.
