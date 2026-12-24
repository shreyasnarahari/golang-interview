# Diagnosis

## Root cause

Check, then act. `Pay` looks for the key in one critical section and stores the receipt in another. Between the two is the charge itself, which takes a second. A second request that arrives in this time finds nothing and charges again. Each access to the map is locked, and still nothing protects the rule "one key, one charge".

## Evidence

- `show` finds double charges only in a small part of the trials, because its charge returns at once. With a `time.Sleep` in the charge, it is every trial. The window is exactly as long as the charge.
- `-race` is silent. This is a race condition and not a data race.
- In the log, the two charges for one key overlap in time. If the second request starts after the first has ended, there is no double charge.

## Why this fix is enough

The decision "I am the one who charges" is now made in a single critical section: either the key is there, or it is inserted. So for each key there is at most one charge in progress. The others wait for its result, on a channel and without the lock, so other keys are not held up. A failed charge removes the key before it wakes up those who wait, and the next request starts again.

Holding the lock during the charge would also prevent the double charge. All customers would then pay one after the other.

This protects one process. With several instances, the same decision has to be made in the database, with a unique index on the key, or by the provider, who accepts an idempotency key as well.
