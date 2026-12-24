# Explain: sync and atomics

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Every access to a map is locked, `-race` is silent, and an account can still go below zero. How?
2. Describe the exact order of events in which a goroutine deadlocks by calling `RLock` twice.
3. In `GetOrLoad`, why must the result be stored and the call removed in one critical section? What does a user see if they are two?
4. When is `atomic.Pointer` better than an `RWMutex` for configuration, and which rule must everybody follow?
5. A colleague proposes `sync.Map` for a session store with a limit on the number of sessions. What do you answer?
