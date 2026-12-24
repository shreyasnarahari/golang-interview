# Diagnosis

## Root cause

`Backup` holds the lock while it writes to `w`. So the lock is held for as long as the disk takes, or the network, or whatever `w` is. The read lock does not help: it lets other readers in *until a writer arrives*. `SetAll` then waits for the backup, and a waiting writer blocks every new reader. From that moment, all calls of `Get` hang until the backup is done. Without writers, the mistake cannot be seen, and there were none on the test system.

## Evidence

- In `show`, the slowest `Get` takes a few microseconds, and during the backup several hundred milliseconds. That is the time which 800 writes of 1 ms take.
- Without the goroutine that calls `SetAll`, the slowest `Get` during a backup is as fast as before.
- A goroutine dump during the stall shows `Get` in `RWMutex.RLock`, `SetAll` in `RWMutex.Lock`, and `Backup` in `Write`. Only the last of these is not waiting for a lock.

## Why this fix is enough

The lock is now held only for `maps.Clone`. That is work in memory, whose time depends on the number of values and not on the speed of a device. The clone is made in one critical section, so the backup is still the state of one moment. The strings are shared and not copied, because they are immutable.

Locking again for each key would make the pauses shorter still. But then a `SetAll` can come between two keys, and the backup contains half of a change.

If a million entries are too many to copy at once, the store can publish an immutable map through an `atomic.Pointer`. Then `Backup` only loads the pointer, and `SetAll` pays for the copy.
