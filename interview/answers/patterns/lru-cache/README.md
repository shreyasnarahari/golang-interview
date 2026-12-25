# An LRU cache with deadlines: answers

The code is in [`lru.go`](lru.go).

**What they look at:** a map and a doubly linked list, and that each knows the way to the other: the entry has its key, or eviction cannot remove it from the map. `container/list` is fine as well, and saves time. A ring with a root saves all questions about `nil`.

**The usual mistakes:** an `RWMutex` with `RLock` in `Get`, which changes the list. Updating an existing key evicts another one although there was room. Reading an entry makes it live longer.

## The three questions

1. The size is limited, so memory is too. They push out nobody who is used, because they move to the end of the list. It matters if the values are large, or must not be kept for longer, such as personal data. Then a second order by deadline is needed (a heap, or a list if all have the same ttl), and one timer for the earliest.
2. Shards: 16 caches, chosen by a hash of the key, each with a lock and a sixteenth of the size. The order is then only right within a shard, which nobody notices. Or a cheaper order: CLOCK only sets a bit on a read, so reading works with a read lock.
3. All of them miss, and all go to the database at the same time. One should load while the others wait: singleflight, as in the unit [`sync-atomics`](../../../../2-concurrency/sync-atomics/). In addition, spread the deadlines at random, or let one refresh the entry shortly before its end.
