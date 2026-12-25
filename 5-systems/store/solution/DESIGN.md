# Design log of the reference

These are the decisions of the reference solution. Others are possible. What counts is that the costs are known.

### D1. An immutable tree and one pointer to it (M1)

**Decision:** The data is in an immutable treap. A write builds a new tree that shares all but about 2 ln *n* nodes with the old one, and stores the new root in an atomic pointer.
**Rejected:** A map with a lock, and sorting for a loop. Simple and faster for single keys, but a loop over a million keys either blocks all writers while it copies them or does not see one moment. Also rejected: a mutable B-tree with versions per item. It needs less memory per write, and somebody has to clean up old versions.
**Costs:** Measured with a million keys: a write allocates 26 nodes and takes 14 µs, and a read follows 25 pointers and takes 0.3 µs. A map would be several times faster.
**Wrong if:** the profile of a store that does not wait for its disk shows mostly `join` and the garbage collector.

### D2. Deadlines are hints, the tree is the truth (M1)

**Decision:** A heap has the deadlines. When one is due, the item in the tree is looked at again, and only if *it* has expired, it is removed. Overwriting leaves an old entry behind, and when there are too many of them, the heap is rebuilt from the tree.
**Rejected:** Removing the old entry from the heap with every write. That needs a position for every key. Also rejected: removing expired keys only when somebody reads them, because then a store that nobody uses never gets smaller.
**Costs:** One write in a while pays for the rebuilding. With 900,000 deadlines, that is a pause of 0.6 seconds for all writers, measured.
**Wrong if:** the p99.9 of writes shows a step that grows with the number of keys.

### D3. Purge in portions (M1)

**Decision:** At most 1000 expired keys are removed while the lock is held. Then the timer fires again at once.
**Rejected:** All at once. If a million keys expire together, every writer waits for seconds.
**Costs:** `Len` still removes all of them, because it promises an exact number.

### D4. Replies are sent before the connection waits (M2)

**Decision:** The reader sends the buffered replies before every read from the network. So a pipeline is answered in few packets, and nobody waits for a reply that lies in our buffer.
**Rejected:** Looking into the input buffer to see whether another command follows. The first version did that. It was wrong when the client had sent half a command and was waiting for the replies before it.
**Costs:** Nothing that was measured.

### D5. Say goodbye before closing (M2)

**Decision:** To end a connection, close only our direction. If nothing comes from the client within 250 ms, close. If something does come, drop it until the client closes its side, for at most `WriteTimeout`.
**Rejected:** `Close` alone. What was written may still be in the send buffer of the kernel. If input arrives for a socket that is closed, the kernel sends a reset and throws the buffer away. Then commands were executed, answered, and the client never knows.
**Also rejected:** 250 ms altogether, which was the first version. It passed every test until one had a client that reads a reply of 3 MB slowly, and goes on sending. That client got 1.6 MB, each time.
**Costs:** A shutdown takes 250 ms longer when a silent client does not close its side, and up to `WriteTimeout` if one goes on sending and never does. The context of `Shutdown` limits both.
**How it was found:** by mistake. A test failed on a busy machine, with resets, and I took this for the reason. It was not: the test had clients that were not accepted yet when the listener closed. Only the attempt to *show* the supposed mistake led to the real one.

### D6. The most memory for one client (M2)

A read buffer of 16 KiB, a write buffer of 16 KiB, one command of up to `MaxCommand` (while it grows, up to twice as much), and one reply. `RANGE` keeps up to `MaxCommand` bytes of values, or one item. With the default of 1 MiB, that is about 4 MiB, and with 1000 clients 4 GiB. Whoever has less memory has to lower `MaxConns` or `MaxCommand`.

### D7. Sync first, then show (M3)

**Decision:** A record goes to the log, then comes the sync, then the change becomes visible, then the client gets its answer.
**Rejected:** Making it visible before the sync. Then a second client can read a value, act on it, and the value never existed after a power loss. Nobody was lied to about their *own* write, and yet the store has lied.
**Costs:** A reader sees a value some milliseconds later.

### D8. Frames say what was durable (M3)

**Decision:** Every frame has a checksum, a number, and the number of the last frame that was synced before it. If a frame is damaged and a later one says that it had been durable, the disk has lost data: report it. Otherwise it was never finished: drop it.
**Rejected:** "A bad frame at the end is unfinished, one in the middle is damage." After a power loss, the end of a file can have a gap *and* valid data behind it, if there were several frames without a sync.
**Costs:** 24 bytes per frame.
**Known limit:** The very last frame has no successor. If exactly this one rots after a crash, it looks unfinished, and an acknowledged write is dropped. After an orderly end, there is a mark behind it, so this cannot happen.

### D9. Do not trust what you have just read (M3)

**Decision:** `Open` writes the last log again, into a new file, and syncs it, before it answers anybody.
**Rejected:** Opening the file for appending. If the process before was killed between a write and its sync, we see the data, and it is only in the memory of the kernel. Syncing it now helps in that case. It does not help after a sync that has failed, because then Linux marks the pages as clean, and later syncs have nothing to do.
**Costs:** Opening takes as long as copying the last log. Frequent snapshots keep it short.

### D10. After a failed sync, stop (M3)

**Decision:** No further write is accepted. Reading goes on. An operator has to look at the disk, and start the process again.
**Rejected:** Trying again (see D9). Ending the process: that would be right too, and simpler. But a cache that can still be read is worth something in an outage.
**Costs:** One bad moment of the disk needs a restart.

### D11. A full disk is not the end (M3)

**Decision:** A write that does not fit is cut off again, and returns an error. When there is space, writes work again.
**Costs:** If cutting off fails too, the store stops as in D10.
**Known limit:** A snapshot needs space before it frees any. On a disk that is completely full, it does not help.

### D12. One goroutine owns the log (M5, replaces the lock from M3)

**Decision:** Writes go to a committer through a channel. It takes all that are waiting, writes them together, syncs once, and answers.
**Rejected:** A lock under which the first writer syncs for all others. That needs one goroutine less. But a rotation, a background sync and the end would need the same lock, and here they are only other messages.
**Costs:** Two switches between goroutines per write. A single client is 2% slower than before (558 against 571 writes per second, p = 0.014, see the report). I had expected no difference.
**Wrong if:** most installations have a single writer.

### D13. The writes of a pipeline share a sync (M5)

**Decision:** The server starts the writes of a pipeline one after the other, and waits for all of them before it does anything else.
**Costs:** The server knows a method that the `Backend` need not have. The writes that are on their way need memory. There are at most 128, and they are settled when they have more than `MaxCommand` bytes, which adds up to two times `MaxCommand` to D6. The first version limited only their number. That would have been 128 MiB for one client.

### Questions of M4

- **What the fake does not have:** a disk that lies about its syncs, a file system that is damaged itself, sectors that are written in the wrong place, and time. `MkdirAll` is durable at once.
- **How do I know that something was tried?** Broken versions of the store are part of the suite. One of them needed two failures in a certain order, and three attempts at the tests.
