# Specification of the store

A key-value store with a network interface, which keeps its promises when things fail. You build it in five milestones, and each one builds on your own code from the one before.

This file says **what must be true**, and under which conditions somebody will try to make it false. It never says how. If a decision looks as if it were missing here, it is yours: write it down in [`DESIGN.md`](DESIGN.md).

## Data

- A key and a value are strings of bytes. Every byte is allowed, and both may be empty.
- Keys are ordered byte by byte.
- An item can have a deadline, a moment of the wall clock. At that moment, the item is gone.

## M1. Core: [`m1-core/`](m1-core/store.go)

`Get`, `Set`, `Delete`, `CompareAndSwap`, deadlines, and a loop over a range of keys.

1. Every history of concurrent operations on a key is linearizable.
2. An expired key is never visible, and expiry never removes a newer value.
3. Memory is proportional to the live data, and not to the number of operations.
4. A loop over a range sees one moment of the store, and does not block writers for as long as it runs.

**What will be tried:** many clients on two keys, with the recorded history checked for an explanation. Writes to a key at the moment of its deadline. A million writes to 20 keys. A store that nobody touches after everything in it has expired. Writing, deleting and looping again from within a loop.

