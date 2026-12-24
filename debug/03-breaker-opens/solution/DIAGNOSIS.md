# Diagnosis

## Root cause

There are two independent mistakes in the state machine.

1. **`failures` counts all failures since the start**, and not the ones in a row. Only a successful probe sets it back to zero. In the closed state, a success does nothing. So a few failures per day are enough, however many calls work in between.
2. **The half-open state lets everybody through.** The first call after the pause changes the state from open to half-open. All following ones find a state that is not open, and pass. Nothing records that a probe is on its way.

## Evidence

- `show` has one failure followed by 100,000 calls that work, three times over. The breaker opens with the third failure, after 200,000 successful calls.
- After the pause, all 50 calls reach the service. The contract allows one.
- With a threshold of 1,000, the first complaint disappears for a long time and then comes back. That is a sign of a counter that never goes down.

## Why this fix is enough

Every success in the closed state now sets the counter to zero, so it can only reach the threshold through failures in a row. The decision about the probe is made under the lock, together with the change of state: only the call that turns "open" into "half-open" gets through. The others find "half-open" and are turned away, until the probe has ended one way or the other. The end is recorded in a `defer`. Otherwise a panic in the probe would leave the breaker half-open for ever.

One more case came up on the way: a call that began before the outage and returns after it. Its result says nothing about the present, so it no longer changes anything while the breaker is not closed.
