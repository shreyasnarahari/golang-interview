# Diagnosis

## Root cause

`Touch` puts a new session into the queue each time and leaves the old one in it. The comment says that `Purge` skips such entries. That is true, but `Purge` gets to them only when they reach the front, one `ttl` after they were made. So the queue has one entry for every *request* of the last 24 hours, instead of one for each user. The structure is not a leak in the strict sense: everything is released in the end, only much too late.

## Evidence

- `show` counts 1 session all the time, while the heap grows evenly, by 54 MiB for a million requests.
- The heap profile names `sessions.(*Store).Touch` and `sessions.(*queue).Push`. It does not name the map. With one user, the map has one entry, and the theory about the map cannot be right.
- With a `ttl` of one millisecond, the memory stays constant. So the growth depends on the time that entries have to wait.

## Why this fix is enough

There is now exactly one entry for each user in both structures, and `Touch` changes that entry. `heap.Fix` restores the order of the queue in logarithmic time. For this, an entry has to know its position, which `Swap` and `Push` keep up to date. The size of both structures is the number of sessions, and the special case in `Purge` is gone.

Compacting the queue when most entries are stale would also limit the memory, and it needs no index. It is the better choice if the entries are immutable for another reason.
