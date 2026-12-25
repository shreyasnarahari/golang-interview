# The defence of the reference

What a good answer contains, for the reference in `solution/` after M5. Your own store may give other answers that are just as good. **Insist on** says where an examiner should not give in.

## Durability

1. `s.log.sync()` in `Store.sync`, when it has returned nil. One instruction earlier, the write may be gone after a power loss, and nobody was told that it was safe, so no promise is broken. If the machine dies between the sync and the reply, the write is there and the client does not know. Clients have to be able to repeat a write.
   *Insist on:* the second case. Many say "then it is lost".
2. This write gets an error, and all later ones too, until the store is opened again. The kernel may have dropped the pages and marked them as clean, so the next `fsync` has nothing to do and succeeds. *Evidence:* the mutant `retries-after-a-failed-sync`.
3. Not necessarily. It may be only in the kernel's cache, so `renew` writes the last log again and syncs it before anybody gets an answer. *Insist on:* why a plain sync is not enough (question 2, one process later). *Evidence:* the mutants `trusts-what-it-reads` and `syncs-what-it-reads`.
4. When the snapshot has its content synced, then its name, then the directory. Power loss before: the old logs are there and count. After: they are superfluous, and whatever is left of them is removed later. *Insist on:* recovery. If the process was killed between the rename and the sync of the directory, the next one *sees* the snapshot, and has to sync the directory itself before it removes anything.
5. Unfinished or rotten. If a later frame says that this one was durable, it has rotted: `ErrCorrupt`. Otherwise it was never finished. After a crash, one cannot be sure about the very last frame. After an orderly end, one can, because of the mark behind it.
   *Insist on:* the admission. "Yes, always" is a 0.
6. Up to `SyncEvery` of acknowledged writes, if the *machine* dies. Nothing if only the process dies, because the writes have left it. *Evidence:* `TestSyncEvery` does both.

## Concurrency

7. After M5: `Store.snapshots` is held during a snapshot, and inside of it, `core.Store.mu` for moments. The committer holds only `core.Store.mu`. The server has `Server.mu`, and inside of it `conn.mu` in `Shutdown`. The two groups never meet, because the server holds no lock while it calls the store. If `conn` took `Server.mu` while holding its own, a shutdown could block for ever.
8. All writes go through one goroutine, and `batch.add` compares with what the writes before it *in the same batch* have done. *Evidence:* the mutant `batch-sees-the-past`, and `TestSwapsInABatch`.
9. The tree as it was when `Range` was called. Nobody waits. It costs memory: what the writers replace meanwhile cannot be freed until the loop ends.
10. Either the deadline is handled first, and then the new value is written: it stays. Or the new value comes first. Then the entry in the heap is old, `purgeLocked` looks at the item in the tree, sees that it is alive, and leaves it. *Evidence:* the mutant `expiry-race`.
11. Those that the connection had read were executed, and their replies were sent before the connection ended. Those that were still in the kernel were never executed. *Insist on:* how the client can tell. It cannot, for the ones without a reply that it did not get because of its own side.
12. One for `Accept`, one per connection, the committer, `Shutdown`'s helper, the snapshots of the daemon, and the timer of the core store for moments. The owners: `Serve` ends with the listener, the connections are waited for with `Server.done`, the committer ends with `Close`, which waits for `stopped`.

## Limits and failures

13. See D6 and D13 in the design log. With the defaults, some 6 MiB. *Insist on* the sum, and on `RANGE`.
14. `SET` returns an error, and `GET` works. When there is space, writes work again without a restart. *Evidence:* `TestDiskFull`.
15. The clients that are connected notice nothing. New ones hang in the backlog of the listener until `Accept` works again, which is tried with growing pauses.
16. 10 MB: they are copied five times on their way in, and a batch of them takes the log for a long time. Stream them, or refuse them. Ten million keys: opening takes minutes, and a rebuild of the deadlines stops all writers for seconds. Keep the index per shard, or the data on disk. 90% writes: nothing changes in the log. The tree makes garbage in proportion.

## Evidence

17. Specification and memory model: that a value stored in an atomic pointer is seen completely, and that strings do not change. Documentation: `Sync`, deadlines of connections, `Shutdown`. Behaviour of the kernel and not of Go at all: what a failed `fsync` leaves behind. Today's runtime: that the committer gets its turn soon, and all numbers.
18. They reject six broken versions, and 13 more in M3. They cannot find a disk that lies, a file system with bugs, a power loss on a real machine, or a mistake that needs three failures in a row.
19. See the [report](m5-performance/REPORT.md). *Insist on* a calculation or a goroutine profile. A CPU profile of an idle process proves nothing.
20. An honest candidate: there are no metrics at all. A store that has stopped accepting writes (question 2) logs nothing until somebody complains. The length of the log, the age of the last snapshot, the time per sync and the state "refuses writes" have to be visible, and the last one has to wake somebody up.

## One trial

The author of the reference took the role of both sides, on 2026-12-25, with the rule that a 3 needs a test or a line on the screen. That is no independent examination, but it showed whether the questions and the scale work.

| | Points | Total |
|---|---|---|
| Durability, 1 to 6 | 3 3 3 3 3 3 | 18 |
| Concurrency, 7 to 12 | 2 3 2 3 3 2 | 15 |
| Limits and failures, 13 to 16 | 2 3 2 1 | 8 |
| Evidence, 17 to 20 | 2 3 3 1 | 9 |

**50 of 60.** The weakest answers: 16 was reasoned without a measurement for large values and many keys. 20 names a gap that the system still has. 7 and 12 have no test that would notice a change.

What the trial changed: question 13 first got the answer "about 4 MiB", and adding it up for the design log showed 128 MiB for one client with a pipeline of large values. The limit in bytes in `m2-server` of M5 comes from there. That is what the questions are for.
