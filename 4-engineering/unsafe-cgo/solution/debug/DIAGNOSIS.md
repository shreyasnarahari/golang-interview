# Diagnosis

## Root cause

`Table.entries` has addresses as `uintptr`. For the garbage collector, a `uintptr` is a number and not a pointer. `ID` allocates an entry, and after it returns, nothing refers to that entry any more. The next collection frees it, and the memory is used for something else. `Word` turns the number into a pointer again and reads whatever is there now: a string of somebody else, or half of one.

`go vet` would have said "possible misuse of unsafe.Pointer" about `(*entry)(unsafe.Pointer(a))`. The detour in `at` does the same thing in a way that vet does not recognise. It has silenced the message and not repaired the cause.

## Evidence

- It takes a garbage collection. With `GOGC=off`, the mistake does not occur. With `runtime.GC()` after filling the table, and some allocations of the same size, almost every word is wrong. That explains the unit tests and the small index: there was no collection.
- `GODEBUG=clobberfree=1` overwrites memory when it is freed. With it, `Word` fails at once, without other allocations.
- The race detector reports nothing, because there is no data race. All accesses have the lock.

## Why this fix is enough

The entries have no addresses any more. Every word is a part of a chunk, and the table holds the chunks as strings, which the collector knows. `spans` has only numbers, and they are positions within a chunk and no addresses.

The purpose of the "optimisation" is still met: the collector does not look into an array of spans, because its type has no pointers, and there is one string for each 64 KiB of text. One set of pointers is left, the keys of the map. Whoever wants to get rid of those too needs a map from a hash to a number, and has to handle collisions.

The regression test forces a collection and fills the freed memory with objects of the same size.
