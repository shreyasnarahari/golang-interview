# Diagnosis

## Root cause

There are three, and each needs its own repair.

1. **Shared state.** Every test uses `registry.Default`. `TestInstancesAreSorted` and `TestRemoveTakesOutOneInstance` call `t.Parallel`, and both use `10.0.0.1` of the service `api`, so one removes what the other has just added. `TestMain` makes the sharing look intended, but it only swaps one shared registry for another.
2. **Real time.** `TestHeartbeatRenews` sleeps for 15 ms and expects less than 20 ms to have passed. `time.Sleep` promises *at least* the duration. On a busy machine it takes longer, and the instance has expired.
3. **Order dependence.** The first three tests share the service `db`. In source order, `TestInstanceExpires` stands between the other two, and its sleep happens to clear the registry. In another order, `TestHeartbeatAddsAnInstance` and `TestHeartbeatRenews` find each other's instance. `TestInstanceExpires` depends on the order in a quieter way: it adds nothing itself, so without `TestHeartbeatAddsAnInstance` before it, it passes and checks nothing.

## Evidence

- `go test -shuffle=on` prints the seed. `-shuffle=<seed>` repeats that order, so a failure becomes reproducible.
- Running only `-run 'Sorted|Remove'` failed in 3 of 30 processes here, in source order. With `-parallel=1`, it failed in none. So those two tests disturb each other, and shuffling has nothing to do with it.
- `-run Renews` failed in none of 30 processes on an idle machine, and in 1 of 30 while 16 busy loops ran on 8 CPUs. A failure that needs load and no other test points to time.
- With `-shuffle=on`, 26 of 30 processes failed. Shuffling did not cause this. It revealed it.
- `go test -run Expires` passes alone, with nothing to expire. Replace the body of `Instances` by `return nil`, and it still passes.

## Why this fix is enough

Every test creates its own registry, so there is no state to share and no order to depend on. `TestMain` had no other purpose and is gone. The two tests about time run in a `synctest` bubble, where time moves only when every goroutine is blocked, so the machine's load has no effect. That also allows the tests to check the exact boundary, which they could not do before.

Removing `-shuffle=on` would only have hidden the third cause, and left the other two.
