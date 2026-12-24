# Explain: allocation

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. `func newT() *T { return &T{} }`. Does it allocate? Give the complete answer.
2. `-gcflags=-m` says "make([]byte, n) does not escape", and the benchmark says one allocation per operation. Who is right?
3. You put a `[]byte` into a `sync.Pool` after you have returned a part of it to the caller. Describe what the user sees, and why no test finds it.
4. A map held ten million sessions during an attack and holds a thousand now. The process still uses 500 MB. Why, and what can you do?
5. A colleague passes a struct of 32 bytes by pointer "to avoid the copy". When does this make the program slower?
