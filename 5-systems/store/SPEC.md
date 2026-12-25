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

## M2. Network server: [`m2-server/`](m2-server/server.go)

A part of RESP2, the protocol of Redis, so that `redis-cli -p PORT` works. Clients may send several commands without waiting for replies.

| Command | Reply |
|---|---|
| `PING [text]`, `ECHO text` | `PONG`, or the text |
| `GET key` | the value, or nil |
| `SET key value [EX seconds \| PX milliseconds]` | `OK` |
| `DEL key [key ...]` | how many there were |
| `CAS key old new` | 1 if it was swapped, otherwise 0. Redis has no such command. |
| `PTTL key` | milliseconds until the deadline, -1 without one, -2 without the key |
| `RANGE from to limit` | keys and values in turn, from `from` to before `to`. At most `limit` items, and fewer if they are large. An empty `to` has no end. |
| `DBSIZE` | the number of keys |
| `COMMAND ...` | an empty list. `redis-cli` asks for it when it starts. |
| `QUIT` | `OK`, and then the end |

Names of commands and options may be in lower case. A command can also come as one line of words, as typed by hand. After an error in a command, the connection goes on. After an error in the protocol, it ends, because nobody knows where the next command begins.

1. Any sequence of bytes gets valid replies or a clean close, and never causes a panic.
2. The memory of a connection is bounded, whatever its client sends, or fails to read.
3. The replies to pipelined commands come in order.
4. During a shutdown, each command is answered or was never executed.
5. Beyond the limit, new clients are refused with an error, and the others notice nothing.
6. An error from `Accept` that passes does not end the server.

**What will be tried:** a fuzzer. Lengths of two billion. Clients that never send the end of a line, send one byte at a time, ask for gigabytes and do not read, or send half a command and wait. A shutdown while ten clients send without a pause, with a count of what was executed and what was answered. A shutdown while a client reads three megabytes slowly. A process without file descriptors.

## M3. Durability: [`m3-durability/`](m3-durability/store.go)

The same store, on disk. You decide about the files. The interface to the file system is given in [`harness/vfs/`](harness/vfs/vfs.go), and its comments say what an operating system does *not* promise.

1. **An acknowledged write is never lost**, under the sync policy that was chosen.
2. A value that somebody has read is not lost either.
3. An unfinished record at the end is discarded, and the store opens.
4. Damage anywhere else is reported, and never skipped silently.
5. Recovery gives the same state, whether or not a snapshot was in progress.
6. After a failed sync, no further write is acknowledged.
7. A write that returned an error is not visible, but it may be there after a restart.
8. A snapshot limits the space on disk, and does not stop the writers.

**What will be tried:** the power fails during each single operation on the file system. It fails again while the store recovers. Writes stop in the middle, syncs fail, the disk is full. Every bit of every file flips. The last record is cut at every byte.

**What a power loss does here:** what was synced stays. Of everything else, any part may be there or not, and in any order. A name in a directory is also something that has to be synced.

## M4. Failure testing: [`m4-failure/`](m4-failure/README.md)

You build the evidence that M3 works: a file system that forgets, and tests that use it, and tests that kill the real program.

1. The fake drops everything that was not synced, also names. It can fail in the middle of a write, fail to sync, and be full. What a failed sync has dropped never comes back.
2. Your tests accept the reference and reject all six broken versions of M3.
3. Every failure prints a seed that repeats it.
4. No acknowledged write is lost in 1,000 simulated power losses and 200 kills of the real process.

## M5. Performance: [`m5-performance/`](m5-performance/README.md)

Measure, find the limit, move it, and prove it. All checks of M1 to M4 still have to pass.

1. The load generator sends at a fixed rate, and measures from the moment at which a request was due.
2. At least twice the throughput of your baseline at the same p99, or the same throughput at half the p99. The same machine, the same sync policy.
3. Each claim is supported by `benchstat` with at least 10 samples on each side.
4. One improvement that did not work is written up too.
