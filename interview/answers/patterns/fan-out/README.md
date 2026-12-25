# Fan out, and give up in time: answers

The code is in [`fanout.go`](fanout.go).

**What they look at:** whether you ask what "give up" means. Here, partial results are useful, so an error must not end the others, and `errgroup` with its context would be wrong. Each goroutine writes its own element of the slice, so there is neither a lock nor a channel to size.

**The usual mistakes:** a result channel without room, on which goroutines block for ever after the time is up. The semaphore is taken *before* the goroutine starts, and the loop blocks although the time is up. A panic in one backend ends the whole process.

## The three questions

1. `wg.Wait` waits for it, so the function is late. To return anyway, let the goroutines send into a channel with room for all results, and stop collecting when `ctx` ends. The goroutine still lives until its backend returns. That is a leak with an end, or without one, and it needs a metric. The better repair is in the backend.
2. Derive a context, send results into a channel with room for all, and cancel after the first one without an error. The others then end by themselves. That is `First` in the unit [`lifetimes`](../../../../2-concurrency/lifetimes/).
3. A hedged request: if there is no answer after the time in which 95% usually answer, ask a second replica, take the first answer, and cancel the other. That costs some 5% more requests. Only for requests that may be repeated, and with a limit, or it makes an overload worse.
