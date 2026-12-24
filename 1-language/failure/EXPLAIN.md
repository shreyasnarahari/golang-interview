# Explain: failure

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Your package returns `fmt.Errorf("get order: %w", err)`, where `err` comes from the database driver. What have you promised, and to whom?
2. `defer f.Close()` after writing a file: what is wrong with it? Show the repair.
3. A function recovers a panic, closes a connection and calls `panic(v)` again. What gets lost, and what would you write instead?
4. An HTTP server recovers panics in handlers. Name a case in which it would be better if the process ended.
5. Why does the Undo of a transaction need another context than the Do?
