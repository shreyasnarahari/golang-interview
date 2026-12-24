# Channels and select: hand over, do not share

A channel does two things at once: it passes a value, and it orders the two goroutines. Use one when something **changes hands**: a job, a result, the news that work has ended. Use a mutex when several goroutines look at the same state for a moment. A channel that protects a counter is a mutex with more ways to fail.

A good test: after the send, does the sender still use the value? If yes, you are sharing memory, and the channel does not protect it.

## The table to know by heart

| Operation | nil channel | open channel | closed channel |
|---|---|---|---|
| send | blocks for ever | blocks while there is no room | panics |
| receive | blocks for ever | blocks while there is nothing | zero value at once, `ok` is false |
| close | panics | works | panics |

All of this is **[spec]**. Values that are still in the buffer when the channel is closed are delivered first.

Two rules follow. **Only a sender closes a channel**, because a send to a closed one panics. And **closing is a broadcast**: every receiver sees it, now and later. That makes a closed `chan struct{}` the usual signal to stop.

## Buffers

An unbuffered send completes when a receiver has taken the value. A buffered send completes when the value is in the buffer, and says nothing about the receiver. So a buffer changes the meaning, and not only the speed.

Reasons for a buffer: a known number of sends that must never block (one slot for each sender), a semaphore, or a queue with a limit that you chose on purpose. "It deadlocked without one" is not a reason. A bigger buffer moves the deadlock to a busier day.

## select

- If several cases are ready, one is chosen at random, with equal probability. **[spec]** The order in the source means nothing. If a shutdown has to win, test it separately before the `select`.
- A `default` case makes the `select` return at once. In a loop, that means spinning.
- All channel and value expressions are evaluated once, when the `select` starts. **[spec]** In `case out <- compute():`, `compute` runs even if another case is chosen.
- A nil channel is never ready, so assigning nil **switches a case off**. This is how to merge two inputs of which one is already closed. A closed input is always ready and would turn the loop into a spin.

## Timers

`time.After` in a `select` is fine for a single wait. In a loop that runs often, it creates a timer each time. Since Go 1.23, an unreferenced timer can be collected before it fires, so this costs allocations and is no longer a leak. **[documented]** Also since Go 1.23, no old value can be received after `Stop` or `Reset` has returned. **[documented]** The old advice to drain `t.C` after `Stop` is out of date, and with a new `go` line in `go.mod` it can block for ever.

Decide what a timer measures. "Flush ten seconds after the *first* item" starts it when a batch begins. "After the *last* item" restarts it with each item, and under steady traffic it never fires.

## One goroutine as the owner

The easiest correct design for state with timing is a single goroutine that owns the state and runs a loop around a `select`:

```go
for {
	select {
	case item := <-items: // new input
	case <-timer.C: // time to act
	case <-closing: // finish and return
	}
}
```

Nothing is shared, so nothing needs a lock. Events are handled one at a time, so there are no in-between states. The price is that a slow step holds up everything else. That can be what you want: with an unbuffered input it becomes **backpressure**, and the producer slows down to the speed of the consumer.

## Closing without losing anything

"Accepted" has to mean something. If `Add` returns true, the item must not disappear in a shutdown. With an unbuffered channel, a completed send means that the loop has the item. With a buffered one, items may still sit in the buffer when the loop ends, so it has to drain it first.

Do not close the input channel to signal the end if other goroutines may still send to it. Close a separate `closing` channel, and let the senders select on it.

## Handing over slices

Sending a slice sends a pointer, a length and a capacity. If the sender then reuses the array with `batch = batch[:0]`, it writes into memory that now belongs to the receiver. Allocate a new one, or copy.

## What you may rely on

**Guaranteed:**

- Values arrive in the order in which one goroutine sent them.
- A receive completes after the send of that value has begun, and sees everything that the sender wrote before it.
- Among several ready cases, the choice is uniformly random.

**True today, but not promised:**

- Goroutines that wait for the same channel are served in the order in which they arrived.

## Read next

- [Select statements](https://go.dev/ref/spec#Select_statements) and [Close](https://go.dev/ref/spec#Close) in the specification
- [Go 1.23 release notes, timer changes](https://go.dev/doc/go1.23#timer-changes)
- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
