# Explain: the memory model

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. `done = true` in one goroutine, `for !done {}` in another. Name two different things that can go wrong, and say who causes each: the compiler or the processor.
2. Why does a channel with capacity 1 work as a mutex? Quote the rule, and say which receive and which send it connects.
3. In your ring, which atomic operation publishes the slot, and which one gives it back? What breaks if you swap the write to the slot and the store of the index?
4. A colleague says: "The race is harmless, we only read a stale value for a moment." Give two counter-examples.
5. The race detector has been silent in CI for a year, and a customer's arm64 server returns corrupted data. How can both be true?
