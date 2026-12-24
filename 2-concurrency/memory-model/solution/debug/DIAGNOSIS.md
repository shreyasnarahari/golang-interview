# Diagnosis

## Root cause

Double-checked locking without an atomic. `Name` reads `t.names` before it takes the lock. The goroutine that holds the lock assigns an **empty** map first and fills it afterwards. From that moment, the other goroutines see that the map is not nil, skip the lock, and read a map that is being written.

There are two mistakes on top of each other. The table is published too early, which is why NL can be missing. And it is published without synchronisation. So even if the map were filled first and assigned afterwards, another goroutine might see the pointer and not yet all of the contents, because nothing orders the two for it.

## Evidence

- `show` reports missing answers, or the runtime stops with `concurrent map read and map write`. That check is a courtesy of the map implementation. It does not find every case.
- With `-race`, the report shows the write in `Name.func1`, under the lock, and the previous read in `Name`, without it.
- If `load` waits in the middle, a second caller gets "unknown" every time. This turns a rare event into a test.

## Why this fix is enough

`sync.OnceValue` provides the one edge that was missing: the return of the function is ordered before the return of *every* call. So each caller sees the complete map, and after that the map is only read. Callers that arrive during the load wait for its end. Later ones pay for one atomic load, so the reason for the original trick is gone too.

Filling a local map and assigning it at the end is not enough. It hides the first mistake and keeps the second. The race detector still reports it. An `atomic.Pointer` to the finished map would be correct as well.
