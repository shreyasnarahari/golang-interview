# Explain: lifetimes

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A function starts three goroutines that send to an unbuffered channel, and returns after the first value. What happens to the other two, and to the memory that they refer to?
2. Why must `defer cancel()` come *after* `defer wg.Wait()` in the source?
3. An HTTP handler starts a goroutine that panics. The server recovers panics in handlers. What happens, and why?
4. When is a buffered channel a correct repair for a leak, and when does it only hide one?
5. Your group's `Wait` returns the first error at once, while other functions are still running. Name two things that can go wrong in the caller.
